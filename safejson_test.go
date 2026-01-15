package safejson

import (
	"bytes"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestSafeUnmarshal 测试安全的JSON反序列化
func TestSafeUnmarshal(t *testing.T) {
	// 测试用例：包含大整数的JSON
	jsonStr := `{
		"id": 776739664047378432,
		"small_number": 123,
		"float_number": 123.45,
		"nested": {
			"big_id": 764036183796748288
		},
		"array": [776739664047378432, 123, 456.78]
	}`

	var result map[string]any
	err := SafeUnmarshal([]byte(jsonStr), &result)
	assert.NoError(t, err)

	// 验证大整数没有精度丢失
	id, ok := result["id"].(int64)
	assert.True(t, ok, "id should be int64, got %T", result["id"])
	assert.Equal(t, int64(776739664047378432), id)

	// 验证小整数
	smallNum, ok := result["small_number"].(int64)
	assert.True(t, ok, "small_number should be int64, got %T", result["small_number"])
	assert.Equal(t, int64(123), smallNum)

	// 验证浮点数
	floatNum, ok := result["float_number"].(float64)
	assert.True(t, ok, "float_number should be float64, got %T", result["float_number"])
	assert.Equal(t, 123.45, floatNum)

	// 验证嵌套对象
	nested, ok := result["nested"].(map[string]any)
	assert.True(t, ok, "nested should be map[string]any, got %T", result["nested"])
	nestedID, ok := nested["big_id"].(int64)
	assert.True(t, ok, "nested big_id should be int64, got %T", nested["big_id"])
	assert.Equal(t, int64(764036183796748288), nestedID)

	// 验证数组
	array, ok := result["array"].([]any)
	assert.True(t, ok, "array should be []any, got %T", result["array"])
	assert.Equal(t, int64(776739664047378432), array[0].(int64))
	assert.Equal(t, int64(123), array[1].(int64))
	assert.Equal(t, float64(456.78), array[2].(float64))
}

// TestSafeUnmarshalToStruct 测试解析到struct
func TestSafeUnmarshalToStruct(t *testing.T) {
	jsonStr := `{
		"id": 776739664047378432,
		"username": "test_user",
		"balance": 1234.56,
		"tags": [1, 2, 3]
	}`

	var user struct {
		ID       int64   `json:"id"`
		Username string  `json:"username"`
		Balance  float64 `json:"balance"`
		Tags     []int64 `json:"tags"`
	}

	err := SafeUnmarshal([]byte(jsonStr), &user)
	assert.NoError(t, err)
	assert.Equal(t, int64(776739664047378432), user.ID)
	assert.Equal(t, "test_user", user.Username)
	assert.Equal(t, 1234.56, user.Balance)
	assert.Equal(t, []int64{1, 2, 3}, user.Tags)
}

// TestStandardUnmarshalPrecisionLoss 演示标准json.Unmarshal的精度丢失问题
func TestStandardUnmarshalPrecisionLoss(t *testing.T) {
	// 使用多个测试用例
	testCases := []struct {
		name       string
		value      int64
		shouldLose bool
	}{
		{"2^53 (exact)", 9007199254740992, false},          // 恰好是2^53，可以精确表示
		{"2^53 + 1", 9007199254740993, true},               // 2^53+1，会丢失精度
		{"your ID", 776739664047378432, false},             // 你的ID，恰好可以精确表示
		{"ID with odd low bits", 776739664047378433, true}, // 末位改成奇数，会丢失
		{"another big odd", 764036183796748289, true},      // 奇数，会丢失
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			jsonStr := fmt.Sprintf(`{"id": %d}`, tc.value)

			var result map[string]any
			json.Unmarshal([]byte(jsonStr), &result)

			recovered := int64(result["id"].(float64))
			precisionLost := tc.value != recovered

			fmt.Printf("Value: %d, Recovered: %d, Lost: %v\n",
				tc.value, recovered, precisionLost)

			if tc.shouldLose {
				assert.NotEqual(t, tc.value, recovered,
					"Should lose precision for %s", tc.name)
			} else {
				assert.Equal(t, tc.value, recovered,
					"Should NOT lose precision for %s", tc.name)
			}
		})
	}
}

// TestSafeJSONDecoder 测试安全的JSON解码器
func TestSafeJSONDecoder(t *testing.T) {
	jsonStr := `{
		"user_id": 776739664047378432,
		"username": "test_user",
		"balance": 1234.56
	}`

	decoder := NewSafeJSONDecoder(bytes.NewBufferString(jsonStr))

	var user struct {
		UserID   int64   `json:"user_id"`
		Username string  `json:"username"`
		Balance  float64 `json:"balance"`
	}

	err := decoder.Decode(&user)
	assert.NoError(t, err)
	assert.Equal(t, int64(776739664047378432), user.UserID)
	assert.Equal(t, "test_user", user.Username)
	assert.Equal(t, 1234.56, user.Balance)
}

// TestSafeUnmarshalToMap 测试直接解码到map
func TestSafeUnmarshalToMap(t *testing.T) {
	jsonStr := `{
		"id": 776739664047378432,
		"name": "test",
		"items": [1, 2, 3]
	}`

	result, err := SafeUnmarshalToMap([]byte(jsonStr))
	assert.NoError(t, err)

	id, ok := result["id"].(int64)
	assert.True(t, ok, "id should be int64, got %T", result["id"])
	assert.Equal(t, int64(776739664047378432), id)

	name, ok := result["name"].(string)
	assert.True(t, ok)
	assert.Equal(t, "test", name)
}

// TestDecodeToMap 测试解码器的DecodeToMap方法
func TestDecodeToMap(t *testing.T) {
	jsonStr := `{"id": 776739664047378432, "name": "test"}`

	decoder := NewSafeJSONDecoder(bytes.NewBufferString(jsonStr))
	result, err := decoder.DecodeToMap()

	assert.NoError(t, err)
	assert.Equal(t, int64(776739664047378432), result["id"].(int64))
	assert.Equal(t, "test", result["name"].(string))
}

// BenchmarkSafeUnmarshal 性能测试：安全方法
func BenchmarkSafeUnmarshal(b *testing.B) {
	jsonStr := []byte(`{"id": 776739664047378432, "name": "test", "value": 123.45}`)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var result map[string]any
		_ = SafeUnmarshal(jsonStr, &result)
	}
}

// BenchmarkStandardUnmarshal 性能测试：标准方法
func BenchmarkStandardUnmarshal(b *testing.B) {
	jsonStr := []byte(`{"id": 776739664047378432, "name": "test", "value": 123.45}`)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var result map[string]any
		_ = json.Unmarshal(jsonStr, &result)
	}
}

// TestRealWorldScenario 真实场景测试：用户创建API响应
func TestRealWorldScenario(t *testing.T) {
	// 模拟你的日志中的响应数据
	responseJSON := `{
		"code": 0,
		"message": "Success",
		"data": {
			"id": 776739664047378432,
			"username": "test-user-aee4b725-036b-4149-89f7-0d88f7c3cf5d",
			"nickname": "qa-76326542-df81-461a-bf13-65c01425f724",
			"email": "test-user-fbdb5ce0-1040-477c-8d4a-6f18d078544a@test.com",
			"status": 0,
			"created_at": "2025-11-13T17:26:07+08:00"
		}
	}`

	var resp struct {
		Code    int            `json:"code"`
		Message string         `json:"message"`
		Data    map[string]any `json:"data"`
	}

	// 使用安全方法解析
	err := SafeUnmarshal([]byte(responseJSON), &resp)
	assert.NoError(t, err)

	// 验证ID没有精度丢失
	id, ok := resp.Data["id"].(int64)
	assert.True(t, ok, "ID should be int64 type, got %T", resp.Data["id"])
	assert.Equal(t, int64(776739664047378432), id, "ID should not lose precision")

	// 打印验证
	fmt.Printf("Parsed ID: %d\n", id)
	fmt.Printf("ID is correct: %v\n", id == 776739664047378432)
}

// TestEdgeCases 测试边界情况
func TestEdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		json     string
		expected any
	}{
		{
			name:     "very large int64",
			json:     `{"value": 9223372036854775807}`,
			expected: int64(9223372036854775807),
		},
		{
			name:     "negative int64",
			json:     `{"value": -776739664047378432}`,
			expected: int64(-776739664047378432),
		},
		{
			name:     "zero",
			json:     `{"value": 0}`,
			expected: int64(0),
		},
		{
			name:     "float with decimal",
			json:     `{"value": 123.456}`,
			expected: float64(123.456),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result map[string]any
			err := SafeUnmarshal([]byte(tt.json), &result)
			assert.NoError(t, err)
			assert.Equal(t, tt.expected, result["value"])
		})
	}
}

// ExampleSafeUnmarshal 使用示例
func ExampleSafeUnmarshal() {
	jsonData := []byte(`{"user_id": 776739664047378432, "name": "John"}`)

	var result map[string]any
	if err := SafeUnmarshal(jsonData, &result); err != nil {
		panic(err)
	}

	userID := result["user_id"].(int64)
	name := result["name"].(string)

	fmt.Printf("User ID: %d\n", userID)
	fmt.Printf("Name: %s\n", name)

	// Output:
	// User ID: 776739664047378432
	// Name: John
}

// ExampleNewSafeJSONDecoder 解码器使用示例
func ExampleNewSafeJSONDecoder() {
	jsonData := `{"id": 776739664047378432, "name": "Alice"}`

	decoder := NewSafeJSONDecoder(bytes.NewBufferString(jsonData))

	var user struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}

	if err := decoder.Decode(&user); err != nil {
		panic(err)
	}

	fmt.Printf("User ID: %d\n", user.ID)
	fmt.Printf("Name: %s\n", user.Name)

	// Output:
	// User ID: 776739664047378432
	// Name: Alice
}
