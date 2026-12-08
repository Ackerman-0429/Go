// Package dberr 识别数据库层面的约束错误，供业务层转成可读提示。
package dberr

import "strings"

// IsForeignKey 判断错误是否来自外键约束冲突。
//
// MySQL 的两个相关错误码：
//   - 1451 Cannot delete or update a parent row：父记录仍被引用，删除被拒
//   - 1452 Cannot add or update a child row：子记录指向不存在的父记录
//
// 驱动把错误码拼进了 Error() 文本，这里按特征串判断，避免引入驱动类型依赖。
func IsForeignKey(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "foreign key constraint fails") ||
		strings.Contains(msg, "Error 1451") ||
		strings.Contains(msg, "Error 1452")
}
