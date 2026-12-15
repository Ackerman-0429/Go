// Command dbq 执行 SQL 文件并打印结果为 JSON。
// 仅用于本地排查（孤儿数据检查、约束验证），读取 manifest/config/config.yaml 的数据库配置。
//
// 用法：go run ./tools/dbq path/to/file.sql
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	// 空白导入 MySQL 驱动，否则 g.DB() 会报找不到驱动
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"

	"github.com/gogf/gf/v2/frame/g"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: go run ./tools/dbq <file.sql>")
		os.Exit(1)
	}
	raw, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("read sql file:", err)
		os.Exit(1)
	}

	ctx := context.Background()
	db := g.DB()
	// 关掉 SQL 调试日志，只保留结果输出
	db.SetDebug(false)

	for _, stmt := range strings.Split(string(raw), ";") {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		// 跳过纯注释行
		if strings.HasPrefix(stmt, "--") && !strings.Contains(stmt, "\n") {
			continue
		}

		head := strings.SplitN(stmt, "\n", 2)[0]
		fmt.Printf("\n>>> %s\n", head)

		res, err := db.GetAll(ctx, stmt)
		if err != nil {
			fmt.Println("ERROR:", err)
			continue
		}
		if len(res) == 0 {
			fmt.Println("[] (0 rows)")
			continue
		}

		rows := make([]map[string]interface{}, 0, len(res))
		for _, r := range res {
			m := make(map[string]interface{}, len(r))
			for k, v := range r {
				m[k] = v.Val()
			}
			rows = append(rows, m)
		}
		out, _ := json.MarshalIndent(rows, "", "  ")
		fmt.Printf("%s\n(%d rows)\n", string(out), len(rows))
	}
}
