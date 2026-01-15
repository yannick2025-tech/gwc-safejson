// Package safejson Provide safe json serialization and deserialization functions
// to prevent the loss of precision of large integers.
package safejson

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"strconv"
)

// SafeJSONDecoder 提供安全的JSON解码器配置
type SafeJSONDecoder struct {
	reader io.Reader
}

// NewSafeJSONDecoder 创建一个安全的JSON解码器
func NewSafeJSONDecoder(reader io.Reader) *SafeJSONDecoder {
	return &SafeJSONDecoder{reader: reader}
}

// Decode 解码JSON到目标结构，自动处理大整数精度问题
func (d *SafeJSONDecoder) Decode(v interface{}) error {
	decoder := json.NewDecoder(d.reader)
	decoder.UseNumber() // 使用json.Number避免自动转换为float64

	// 先解码到interface{}
	var rawData interface{}
	if err := decoder.Decode(&rawData); err != nil {
		return err
	}

	// 递归转换json.Number
	convertedData := convertJSONNumbersInterface(rawData)

	// 使用反射直接赋值，避免再次序列化
	return assignValue(reflect.ValueOf(v), convertedData)
}

// DecodeToMap 解码JSON到map，自动处理大整数精度问题
func (d *SafeJSONDecoder) DecodeToMap() (map[string]interface{}, error) {
	decoder := json.NewDecoder(d.reader)
	decoder.UseNumber() // 使用json.Number避免自动转换为float64

	var rawData map[string]interface{}
	if err := decoder.Decode(&rawData); err != nil {
		return nil, err
	}

	// 递归转换json.Number
	return convertJSONNumbers(rawData), nil
}

// SafeUnmarshal 安全地反序列化JSON字节，避免大整数精度丢失
func SafeUnmarshal(data []byte, v interface{}) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	var rawData interface{}
	if err := decoder.Decode(&rawData); err != nil {
		return err
	}

	// 递归转换json.Number
	convertedData := convertJSONNumbersInterface(rawData)

	// 使用反射直接赋值到目标对象
	return assignValue(reflect.ValueOf(v), convertedData)
}

// SafeUnmarshalToMap 安全地反序列化JSON到map
func SafeUnmarshalToMap(data []byte) (map[string]interface{}, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	var rawData map[string]interface{}
	if err := decoder.Decode(&rawData); err != nil {
		return nil, err
	}

	return convertJSONNumbers(rawData), nil
}

// SafeMarshal 安全地序列化为JSON（这个函数主要是为了API一致性）
func SafeMarshal(v interface{}) ([]byte, error) {
	return json.Marshal(v)
}

// SafeMarshalIndent 安全地序列化为格式化的JSON
func SafeMarshalIndent(v interface{}, prefix, indent string) ([]byte, error) {
	return json.MarshalIndent(v, prefix, indent)
}

// assignValue 将转换后的数据赋值到目标reflect.Value
func assignValue(target reflect.Value, data interface{}) error {
	// 🔧 修复1: 处理 nil target
	if !target.IsValid() {
		return fmt.Errorf("target is not valid")
	}

	if target.Kind() == reflect.Ptr {
		if target.IsNil() {
			return fmt.Errorf("target pointer is nil")
		}
		target = target.Elem()
	}

	// 🔧 修复2: 在 Set 操作前再次检查是否可设置
	if !target.IsValid() {
		return fmt.Errorf("target is not valid after dereferencing")
	}

	switch target.Kind() {
	case reflect.Map:
		return assignToMap(target, data)
	case reflect.Struct:
		return assignToStruct(target, data)
	case reflect.Slice:
		return assignToSlice(target, data)
	case reflect.Interface:
		if target.CanSet() {
			target.Set(reflect.ValueOf(data))
		}
		return nil
	default:
		// 基本类型直接赋值
		if target.CanSet() {
			dataValue := reflect.ValueOf(data)
			// 🔧 修复3: 检查 data 是否为 nil
			if data == nil {
				// 对于基本类型，nil 值无法赋值，直接返回
				return nil
			}
			if dataValue.Type().AssignableTo(target.Type()) {
				target.Set(dataValue)
			} else if dataValue.Type().ConvertibleTo(target.Type()) {
				target.Set(dataValue.Convert(target.Type()))
			}
		}
		return nil
	}
}

// assignToMap 将数据赋值到map
func assignToMap(target reflect.Value, data interface{}) error {
	dataMap, ok := data.(map[string]interface{})
	if !ok {
		return fmt.Errorf("data is not a map")
	}

	if target.IsNil() {
		target.Set(reflect.MakeMap(target.Type()))
	}

	for key, value := range dataMap {
		// 🔧 修复4: 检查 key 和 value 的有效性
		keyValue := reflect.ValueOf(key)
		if !keyValue.IsValid() {
			continue
		}

		valueValue := reflect.ValueOf(value)
		if !valueValue.IsValid() {
			continue
		}

		if valueValue.Type().AssignableTo(target.Type().Elem()) {
			target.SetMapIndex(keyValue, valueValue)
		} else if target.Type().Elem().Kind() == reflect.Interface {
			target.SetMapIndex(keyValue, valueValue)
		}
	}

	return nil
}

// assignToStruct 将数据赋值到struct
func assignToStruct(target reflect.Value, data interface{}) error {
	dataMap, ok := data.(map[string]interface{})
	if !ok {
		return fmt.Errorf("data is not a map for struct")
	}

	targetType := target.Type()
	for i := 0; i < target.NumField(); i++ {
		field := target.Field(i)
		if !field.CanSet() {
			continue
		}

		fieldType := targetType.Field(i)
		jsonTag := fieldType.Tag.Get("json")
		if jsonTag == "" || jsonTag == "-" {
			continue
		}

		// 解析json tag
		fieldName := jsonTag
		for j, c := range jsonTag {
			if c == ',' {
				fieldName = jsonTag[:j]
				break
			}
		}

		if value, exists := dataMap[fieldName]; exists {
			// 🔧 修复5: 检查 value 是否为 nil，以及字段是否可设置
			if value == nil {
				// 对于 nil 值，只设置指针类型为 nil
				if field.Kind() == reflect.Ptr {
					if field.CanSet() {
						field.Set(reflect.Zero(field.Type()))
					}
				}
				continue
			}

			// 🔧 修复6: 使用 recover 捕获 panic，提供更好的错误处理
			if err := func() (err error) {
				defer func() {
					if r := recover(); r != nil {
						err = fmt.Errorf("panic during assignValue for field %s: %v", fieldName, r)
					}
				}()
				return assignValue(field, value)
			}(); err != nil {
				// 记录错误但继续处理其他字段，而不是中断
				fmt.Printf("Warning: failed to assign field %s: %v\n", fieldName, err)
				continue
			}
		}
	}

	return nil
}

// assignToSlice 将数据赋值到slice
func assignToSlice(target reflect.Value, data interface{}) error {
	dataSlice, ok := data.([]interface{})
	if !ok {
		return fmt.Errorf("data is not a slice")
	}

	slice := reflect.MakeSlice(target.Type(), len(dataSlice), len(dataSlice))
	for i, item := range dataSlice {
		// 🔧 修复7: 使用 recover 捕获 panic
		if err := func() (err error) {
			defer func() {
				if r := recover(); r != nil {
					err = fmt.Errorf("panic during slice assignValue at index %d: %v", i, r)
				}
			}()
			return assignValue(slice.Index(i), item)
		}(); err != nil {
			// 记录错误但继续处理，而不是中断
			fmt.Printf("Warning: failed to assign slice element at index %d: %v\n", i, err)
			continue
		}
	}

	target.Set(slice)
	return nil
}

// convertJSONNumbers 递归转换map中的json.Number为正确的类型
func convertJSONNumbers(data map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})
	for key, value := range data {
		result[key] = convertJSONNumbersInterface(value)
	}
	return result
}

// convertJSONNumbersInterface 递归转换interface{}中的json.Number
func convertJSONNumbersInterface(value interface{}) interface{} {
	switch v := value.(type) {
	case json.Number:
		return convertNumber(v)
	case map[string]interface{}:
		return convertJSONNumbers(v)
	case []interface{}:
		result := make([]interface{}, len(v))
		for i, item := range v {
			result[i] = convertJSONNumbersInterface(item)
		}
		return result
	default:
		return value
	}
}

// convertNumber 将json.Number转换为合适的类型
func convertNumber(num json.Number) interface{} {
	// 尝试转换为int64
	if i64, err := num.Int64(); err == nil {
		return i64
	}

	// 如果转换失败，尝试转换为uint64（处理更大的正整数）
	if u64, err := strconv.ParseUint(string(num), 10, 64); err == nil {
		return u64
	}

	// 如果都失败，转换为float64（包含小数的情况）
	if f64, err := num.Float64(); err == nil {
		return f64
	}

	// 都失败则返回原始字符串
	return string(num)
}

// PrettyPrint 美化打印JSON（用于日志调试）
func PrettyPrint(v interface{}) string {
	bytes, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Sprintf("Error: %v", err)
	}
	return string(bytes)
}

// IsValidJSON 检查字节数组是否为有效的JSON
func IsValidJSON(data []byte) bool {
	var js json.RawMessage
	return json.Unmarshal(data, &js) == nil
}

// ExtractField 从JSON字节中安全提取指定字段
func ExtractField(data []byte, fieldPath ...string) (interface{}, error) {
	dataMap, err := SafeUnmarshalToMap(data)
	if err != nil {
		return nil, err
	}

	var current interface{} = dataMap
	for _, field := range fieldPath {
		if m, ok := current.(map[string]interface{}); ok {
			current = m[field]
		} else {
			return nil, fmt.Errorf("field path %v not found", fieldPath)
		}
	}

	return current, nil
}

// CompareJSONBytes 比较两个JSON字节数组是否相等（忽略字段顺序）
func CompareJSONBytes(a, b []byte) (bool, error) {
	var aMap, bMap interface{}

	if err := SafeUnmarshal(a, &aMap); err != nil {
		return false, err
	}

	if err := SafeUnmarshal(b, &bMap); err != nil {
		return false, err
	}

	return reflect.DeepEqual(aMap, bMap), nil
}
