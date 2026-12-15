package emailauth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/crypto/bcrypt"

	"goshop/internal/dao"
	"goshop/internal/token"
)

func invalid(message string) error {
	return gerror.NewCode(gcode.CodeValidationFailed, message)
}

func normalize(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || len(email) > 100 || strings.ContainsAny(email, "\r\n") {
		return "", invalid("邮箱格式不正确")
	}
	return email, nil
}

func digest(ctx context.Context, email, purpose, code string) string {
	mac := hmac.New(sha256.New, token.Key(ctx))
	fmt.Fprintf(mac, "email-code:%s:%s:%s", purpose, email, code)
	return hex.EncodeToString(mac.Sum(nil))
}

func Send(ctx context.Context, email, purpose string) error {
	email, err := normalize(email)
	if err != nil {
		return err
	}
	if purpose == "reset" {
		count, err := dao.User.Ctx(ctx).Where("verified_email", email).Count()
		if err != nil || count == 0 {
			return err
		}
	}
	number, err := rand.Int(rand.Reader, big.NewInt(10000))
	if err != nil {
		return err
	}
	code := fmt.Sprintf("%04d", number.Int64())
	nonce := make([]byte, 16)
	if _, err := rand.Read(nonce); err != nil {
		return err
	}
	salt := hex.EncodeToString(nonce)
	hash := salt + ":" + digest(ctx, email, purpose, salt+code)
	now := time.Now().Unix()

	// Update the current challenge only after its resend interval has elapsed.
	_, err = g.DB().Exec(ctx, `INSERT INTO email_verification (email, purpose, digest, sent_at, attempts)
 VALUES (?, ?, ?, ?, 0)
 ON DUPLICATE KEY UPDATE digest=IF(sent_at <= ?, ?, digest),
 attempts=IF(sent_at <= ?, 0, attempts), sent_at=IF(sent_at <= ?, ?, sent_at)`,
		email, purpose, hash, now, now-60, hash, now-60, now-60, now)
	if err != nil {
		return err
	}
	current, err := g.DB().Model("email_verification").Ctx(ctx).Where("email", email).Where("purpose", purpose).Value("digest")
	if err != nil {
		return err
	}
	if current.String() != hash {
		if purpose == "reset" {
			return nil
		}
		return invalid("请等待 60 秒再发送")
	}

	if err := sendMail(ctx, email, code); err != nil {
		_, _ = g.DB().Model("email_verification").Ctx(ctx).Where("email", email).Where("purpose", purpose).Where("digest", hash).Delete()
		g.Log().Warning(ctx, "验证码邮件发送失败", err)
		return gerror.NewCode(gcode.CodeInternalError, "邮件发送失败，请检查邮件服务配置")
	}
	return nil
}

func sendMail(ctx context.Context, email, code string) error {
	cfg := g.Cfg()
	address := cfg.MustGet(ctx, "mail.address", "").String()
	username := cfg.MustGet(ctx, "mail.username", "").String()
	password := cfg.MustGet(ctx, "mail.password", "").String()
	from := cfg.MustGet(ctx, "mail.from", username).String()
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("missing or invalid SMTP address")
	}
	from, err = normalize(from)
	if err != nil {
		return fmt.Errorf("invalid SMTP sender")
	}

	dialer := tls.Dialer{NetDialer: &net.Dialer{Timeout: 10 * time.Second}, Config: &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}}
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(15 * time.Second)); err != nil {
		return err
	}
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	if username != "" {
		if err := client.Auth(smtp.PlainAuth("", username, password, host)); err != nil {
			return err
		}
	}
	if err := client.Mail(from); err != nil {
		return err
	}
	if err := client.Rcpt(email); err != nil {
		return err
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(writer, "From: %s\r\nTo: %s\r\nSubject: GoShop verification code\r\n\r\nYour GoShop code is %s. It expires in 5 minutes.\r\n", from, email, code)
	if err != nil {
		return err
	}
	return writer.Close()
}

func consume(ctx context.Context, email, purpose, code string, apply func(context.Context, gdb.TX) error) error {
	accepted := false
	err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		challenge := tx.Model("email_verification").Where("email", email).Where("purpose", purpose)
		row, err := tx.GetOne("SELECT digest, sent_at, attempts FROM email_verification WHERE email = ? AND purpose = ? FOR UPDATE", email, purpose)
		if err != nil || row.IsEmpty() {
			return err
		}
		if row["attempts"].Int() >= 5 || time.Now().Unix()-row["sent_at"].Int64() >= 300 {
			return nil
		}
		salt, expected, ok := strings.Cut(row["digest"].String(), ":")
		if !ok || !hmac.Equal([]byte(expected), []byte(digest(ctx, email, purpose, salt+code))) {
			_, err = challenge.Increment("attempts", 1)
			return err
		}
		if err := apply(ctx, tx); err != nil {
			return err
		}
		// Keep the timestamp so successful use does not bypass the resend interval.
		_, err = challenge.Data(g.Map{"attempts": 5}).Update()
		accepted = err == nil
		return err
	})
	if err != nil {
		return err
	}
	if !accepted {
		return invalid("验证码无效、已使用或已过期")
	}
	return nil
}

func Register(ctx context.Context, email, code, username, password, nickname string) (uint64, error) {
	email, err := normalize(email)
	if err != nil {
		return 0, err
	}
	if strings.Contains(username, "@") {
		return 0, invalid("用户名不能包含 @")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}
	if nickname == "" {
		nickname = username
	}

	var id int64
	err = consume(ctx, email, "register", code, func(ctx context.Context, tx gdb.TX) error {
		legacy, err := tx.Model(dao.User.Table()).Where("username", email).Count()
		if err != nil {
			return err
		}
		if legacy != 0 {
			return invalid("该邮箱已被用作用户名")
		}
		result, err := tx.Model(dao.User.Table()).Data(g.Map{
			"username": username, "nickname": nickname, "password": string(hash),
			"email": email, "verified_email": email, "status": 1,
		}).Insert()
		if err != nil {
			return err
		}
		id, err = result.LastInsertId()
		return err
	})
	var duplicate *mysql.MySQLError
	if errors.As(err, &duplicate) && duplicate.Number == 1062 {
		return 0, invalid("用户名或邮箱已被使用")
	}
	return uint64(id), err
}

func Reset(ctx context.Context, email, code, password string) error {
	email, err := normalize(email)
	if err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	return consume(ctx, email, "reset", code, func(ctx context.Context, tx gdb.TX) error {
		result, err := tx.Model(dao.User.Table()).Where("verified_email", email).Data(g.Map{"password": string(hash)}).Update()
		if err != nil {
			return err
		}
		count, err := result.RowsAffected()
		if err == nil && count == 0 {
			return invalid("验证码无效")
		}
		return err
	})
}
