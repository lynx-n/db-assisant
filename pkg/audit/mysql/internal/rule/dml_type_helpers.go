// DML 类型兼容辅助函数。

package rule

import (
	math "math"

	ast "github.com/pingcap/parser/ast"
	mysql "github.com/pingcap/parser/mysql"
	tidbTypes "github.com/pingcap/tidb/types"
	parserdriver "github.com/pingcap/tidb/types/parser_driver"
)

const (
	DMLWhereTypeMismatch = "dml_where_type_mismatch"
)

// getValueFromExpr 从ValueExpr中提取实际的数值
func getValueFromExpr(expr *parserdriver.ValueExpr) (int64, bool) {
	if expr == nil {
		return 0, false
	}
	switch expr.Datum.Kind() {
	case tidbTypes.KindInt64:
		return expr.GetInt64(), true
	case tidbTypes.KindUint64:
		val := expr.GetUint64()
		if val <= math.MaxInt64 {
			return int64(val), true
		}
	}
	return 0, false
}

// isIntegerValueInRange 检查整数值是否在目标类型范围内
func isIntegerValueInRange(value int64, targetType byte) bool {
	switch targetType {
	case mysql.TypeTiny:
		return value >= -128 && value <= 127
	case mysql.TypeShort:
		return value >= -32768 && value <= 32767
	case mysql.TypeInt24:
		return value >= -8388608 && value <= 8388607
	case mysql.TypeLong:
		return value >= -2147483648 && value <= 2147483647
	case mysql.TypeLonglong:
		return true
	}
	return false
}

// isIntegerValueInUnsignedRange 检查整数值是否在UNSIGNED类型范围内
func isIntegerValueInUnsignedRange(value int64, targetType byte) bool {
	switch targetType {
	case mysql.TypeTiny:
		return value >= 0 && value <= 255
	case mysql.TypeShort:
		return value >= 0 && value <= 65535
	case mysql.TypeInt24:
		return value >= 0 && value <= 16777215
	case mysql.TypeLong:
		return value >= 0 && value <= 4294967295
	case mysql.TypeLonglong:
		return value >= 0
	}
	return false
}

// isIntegerType 检查是否为整数类型
func isIntegerType(tp byte) bool {
	switch tp {
	case mysql.TypeTiny, mysql.TypeShort, mysql.TypeInt24,
		mysql.TypeLong, mysql.TypeLonglong:
		return true
	}
	return false
}

// isStringType 检查是否为字符串类型
func isStringType(tp byte) bool {
	switch tp {
	case mysql.TypeString, mysql.TypeVarchar, mysql.TypeVarString:
		return true
	}
	return false
}

// isBlobType 检查是否为BLOB类型
func isBlobType(tp byte) bool {
	switch tp {
	case mysql.TypeBlob, mysql.TypeTinyBlob, mysql.TypeMediumBlob, mysql.TypeLongBlob:
		return true
	}
	return false
}

// isDecimalType 检查是否为DECIMAL类型
func isDecimalType(tp byte) bool {
	switch tp {
	case mysql.TypeNewDecimal, mysql.TypeDecimal:
		return true
	}
	return false
}

// isDateTimeType 检查是否为日期时间类型
func isDateTimeType(tp byte) bool {
	switch tp {
	case mysql.TypeDate, mysql.TypeDatetime, mysql.TypeTimestamp:
		return true
	}
	return false
}

// checkIntegerCompatibility 检查整数类型的兼容性
func checkIntegerCompatibility(leftType, rightType byte, leftExpr, rightExpr ast.ExprNode, leftIsUnsigned, rightIsUnsigned bool) bool {
	leftValue, leftIsValue := leftExpr.(*parserdriver.ValueExpr)
	rightValue, rightIsValue := rightExpr.(*parserdriver.ValueExpr)

	// 常量与列的比较：检查常量数值是否在列类型范围内
	if leftIsValue && !rightIsValue {
		if val, ok := getValueFromExpr(leftValue); ok {
			if rightIsUnsigned {
				return isIntegerValueInUnsignedRange(val, rightType)
			}
			return isIntegerValueInRange(val, rightType)
		}
	}

	if rightIsValue && !leftIsValue {
		if val, ok := getValueFromExpr(rightValue); ok {
			if leftIsUnsigned {
				return isIntegerValueInUnsignedRange(val, leftType)
			}
			return isIntegerValueInRange(val, leftType)
		}
	}

	// 常量与常量：如果都是整数类型则兼容
	if leftIsValue && rightIsValue {
		return true
	}

	return false
}

// checkStringCompatibility 检查字符串类型的兼容性
// VARCHAR、CHAR、TEXT 类型在常量与列比较时互相兼容
func checkStringCompatibility(leftType, rightType byte, leftExpr, rightExpr ast.ExprNode) bool {
	_, leftIsValue := leftExpr.(*parserdriver.ValueExpr)
	_, rightIsValue := rightExpr.(*parserdriver.ValueExpr)

	// 常量与列的比较：字符串类型互相兼容
	if (leftIsValue && !rightIsValue) || (!leftIsValue && rightIsValue) {
		return true
	}

	// 常量与常量：兼容
	if leftIsValue && rightIsValue {
		return true
	}

	return false
}

// checkBlobStringCompatibility 检查BLOB与字符串类型的兼容性
// VARCHAR/CHAR/TEXT 常量可以与 BLOB 列比较
func checkBlobStringCompatibility(leftType, rightType byte, leftExpr, rightExpr ast.ExprNode) bool {
	_, leftIsValue := leftExpr.(*parserdriver.ValueExpr)
	_, rightIsValue := rightExpr.(*parserdriver.ValueExpr)

	// 只允许常量与列的比较
	if (leftIsValue && !rightIsValue) || (!leftIsValue && rightIsValue) {
		return true
	}

	return false
}

// isTypeCompatible 检查两个类型是否兼容
//
// 规则判断总体逻辑：
// 1. 【列与列比较】- 严格匹配原则
//   - 两列数据类型必须完全一致，任何类型不一致都返回 false（报错）
//   - 原因：列与列比较时，MySQL可能转换其中一列，导致索引失效
//
// 2. 【列与值比较】- 宽松兼容原则
//
//   - 判断依据：值的大类与列的大类是否一致，且 MySQL 会转换值而非列
//
//   - 如果 MySQL 转换常量值，不影响列索引使用，返回 true（不报错）
//
//   - 如果需要转换列，会导致索引失效，返回 false（报错）
//
//     兼容场景示例：
//
//   - INT 常量 100 与 BIGINT 列比较 → true（MySQL转换值）
//
//   - VARCHAR 常量 'abc' 与 CHAR 列比较 → true（MySQL转换值）
//
//   - VARCHAR 常量与 BLOB 列比较 → true（MySQL转换值）
//
//     不兼容场景示例：
//
//   - INT 列与 VARCHAR 列比较 → false（列与列，严格匹配）
//
//   - INT 常量与 VARCHAR 列比较 → false（跨大类，需要转换列）
//
//   - 字符串常量与 DATE 列比较 → false（需要显式转换函数）
func isTypeCompatible(leftType, rightType byte, leftExpr, rightExpr ast.ExprNode, leftIsUnsigned, rightIsUnsigned bool) bool {
	// 类型完全相同，直接返回兼容
	if leftType == rightType {
		return true
	}

	// 判断是否为列表达式
	_, leftIsColumn := leftExpr.(*ast.ColumnNameExpr)
	_, rightIsColumn := rightExpr.(*ast.ColumnNameExpr)

	// 【关键】列与列比较，必须严格匹配
	// 任何类型不一致都不兼容，因为可能导致其中一列被转换，造成索引失效
	if leftIsColumn && rightIsColumn {
		return false
	}

	// 以下都是常量与列的比较场景
	// 原则：只要 MySQL 转换常量值（而非列），就认为兼容

	// 场景1: 整数类型之间的兼容性
	if isIntegerType(leftType) && isIntegerType(rightType) {
		return checkIntegerCompatibility(leftType, rightType, leftExpr, rightExpr, leftIsUnsigned, rightIsUnsigned)
	}

	// 场景2: 字符串类型之间的兼容性（VARCHAR/CHAR/TEXT）
	if isStringType(leftType) && isStringType(rightType) {
		return checkStringCompatibility(leftType, rightType, leftExpr, rightExpr)
	}

	// 场景3: BLOB类型之间的兼容性
	if isBlobType(leftType) && isBlobType(rightType) {
		return true
	}

	// 场景4: 字符串与BLOB的兼容性
	if (isStringType(leftType) && isBlobType(rightType)) || (isBlobType(leftType) && isStringType(rightType)) {
		return checkBlobStringCompatibility(leftType, rightType, leftExpr, rightExpr)
	}

	// 场景5: DECIMAL类型之间的兼容性
	if isDecimalType(leftType) && isDecimalType(rightType) {
		return true
	}

	// 场景6: 明确不兼容的场景
	// 字符串与日期时间类型不兼容（强制使用显式转换）
	if (isStringType(leftType) && isDateTimeType(rightType)) || (isDateTimeType(leftType) && isStringType(rightType)) {
		return false
	}

	// 场景7: DECIMAL与整数类型不兼容（小数与整数类型不同）
	if (isIntegerType(leftType) && isDecimalType(rightType)) || (isDecimalType(leftType) && isIntegerType(rightType)) {
		return false
	}

	// 其他情况：不兼容
	return false
}
