package helper

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log"
	"math/big"
	"reflect"
	"strings"

	"gopkg.in/yaml.v2"
)

// Template and value comparison helpers moved from the root package
// (alicloud/common.go); package alicloud re-exports them as var aliases
// so the flat layout keeps compiling unchanged.

func CompareJsonTemplateAreEquivalent(tem1, tem2 string) (bool, error) {
	obj1, err := decodeJSONObjectWithNumbers(tem1)
	if err != nil {
		return false, err
	}

	obj2, err := decodeJSONObjectWithNumbers(tem2)
	if err != nil {
		return false, err
	}

	return jsonValuesEqual(obj1, obj2), nil
}

type canonicalJSONNumber struct {
	sign     int
	digits   string
	exponent *big.Int
}

func canonicalizeJSONNumber(value json.Number) canonicalJSONNumber {
	text := value.String()
	sign := 1
	if strings.HasPrefix(text, "-") {
		sign = -1
		text = text[1:]
	}

	exponent := new(big.Int)
	if index := strings.IndexAny(text, "eE"); index >= 0 {
		exponent.SetString(text[index+1:], 10)
		text = text[:index]
	}

	fractionalDigits := 0
	if index := strings.IndexByte(text, '.'); index >= 0 {
		fractionalDigits = len(text) - index - 1
		text = text[:index] + text[index+1:]
	}
	exponent.Sub(exponent, big.NewInt(int64(fractionalDigits)))

	digits := strings.TrimLeft(text, "0")
	if digits == "" {
		return canonicalJSONNumber{digits: "0", exponent: new(big.Int)}
	}
	significantDigits := strings.TrimRight(digits, "0")
	exponent.Add(exponent, big.NewInt(int64(len(digits)-len(significantDigits))))
	return canonicalJSONNumber{sign: sign, digits: significantDigits, exponent: exponent}
}

func jsonNumbersEqual(left, right json.Number) bool {
	leftNumber := canonicalizeJSONNumber(left)
	rightNumber := canonicalizeJSONNumber(right)
	return leftNumber.sign == rightNumber.sign &&
		leftNumber.digits == rightNumber.digits &&
		leftNumber.exponent.Cmp(rightNumber.exponent) == 0
}

func jsonValuesEqual(left, right interface{}) bool {
	switch leftValue := left.(type) {
	case json.Number:
		rightValue, ok := right.(json.Number)
		if !ok {
			return false
		}
		return jsonNumbersEqual(leftValue, rightValue)
	case map[string]interface{}:
		rightValue, ok := right.(map[string]interface{})
		if !ok || (leftValue == nil) != (rightValue == nil) || len(leftValue) != len(rightValue) {
			return false
		}
		for key, leftItem := range leftValue {
			rightItem, exists := rightValue[key]
			if !exists || !jsonValuesEqual(leftItem, rightItem) {
				return false
			}
		}
		return true
	case []interface{}:
		rightValue, ok := right.([]interface{})
		if !ok || (leftValue == nil) != (rightValue == nil) || len(leftValue) != len(rightValue) {
			return false
		}
		for index := range leftValue {
			if !jsonValuesEqual(leftValue[index], rightValue[index]) {
				return false
			}
		}
		return true
	default:
		return reflect.DeepEqual(left, right)
	}
}

func decodeJSONObjectWithNumbers(input string) (map[string]interface{}, error) {
	obj := make(map[string]interface{})
	decoder := json.NewDecoder(strings.NewReader(input))
	decoder.UseNumber()
	if err := decoder.Decode(&obj); err != nil {
		return nil, err
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		if err == nil {
			return nil, errors.New("multiple JSON values")
		}
		return nil, err
	}
	return obj, nil
}

// CompareJsonHasSubset reports whether every key in sub exists in sup with an
// equal value. Used for ForceNew JSON fields the server enriches with extra
// keys after create: the user config is a subset of the server-returned state,
// so the diff should be suppressed instead of forcing replacement.
func CompareJsonHasSubset(sup, sub string) (bool, error) {
	supObj := make(map[string]interface{})
	if err := json.Unmarshal([]byte(sup), &supObj); err != nil {
		return false, err
	}
	subObj := make(map[string]interface{})
	if err := json.Unmarshal([]byte(sub), &subObj); err != nil {
		return false, err
	}
	for k, v := range subObj {
		sv, ok := supObj[k]
		if !ok || !reflect.DeepEqual(sv, v) {
			return false, nil
		}
	}
	return true, nil
}

func CompareArrayJsonTemplateAreEquivalent(tem1, tem2 string) (bool, error) {
	obj1 := make([]map[string]interface{}, 0)
	err := json.Unmarshal([]byte(tem1), &obj1)
	if err != nil {
		return false, err
	}

	canonicalJson1, _ := json.Marshal(obj1)

	obj2 := make([]map[string]interface{}, 0)
	err = json.Unmarshal([]byte(tem2), &obj2)
	if err != nil {
		return false, err
	}

	canonicalJson2, _ := json.Marshal(obj2)

	equal := bytes.Compare(canonicalJson1, canonicalJson2) == 0
	if !equal {
		log.Printf("[DEBUG] Canonical template are not equal.\nFirst: %s\nSecond: %s\n",
			canonicalJson1, canonicalJson2)
	}

	return equal, nil
}

func CompareYamlTemplateAreEquivalent(tem1, tem2 string) (bool, error) {
	var obj1 interface{}
	err := yaml.Unmarshal([]byte(tem1), &obj1)
	if err != nil {
		return false, err
	}

	canonicalYaml1, _ := yaml.Marshal(obj1)

	var obj2 interface{}
	err = yaml.Unmarshal([]byte(tem2), &obj2)
	if err != nil {
		return false, err
	}

	canonicalYaml2, _ := yaml.Marshal(obj2)

	equal := bytes.Compare(canonicalYaml1, canonicalYaml2) == 0
	if !equal {
		log.Printf("[DEBUG] Canonical template are not equal.\nFirst: %s\nSecond: %s\n",
			canonicalYaml1, canonicalYaml2)
	}
	return equal, nil
}

func CompareMapWithIgnoreEquivalent(tem1, tem2 map[string]interface{}, ignore []string) bool {

	if len(tem1) != len(tem2) {
		return false
	}

OuterLoop:
	for key1, val1 := range tem1 {
		for _, item := range ignore {
			if key1 == item {
				continue OuterLoop
			}
		}

		val2 := tem2[key1]
		if val2 != val1 {
			return false
		}
	}

	return true
}

func IsSlicesValuesEqual(left, right []interface{}) bool {
	if len(left) != len(right) {
		return false
	}

	leftMap := make(map[interface{}]struct{}, len(left))
	for _, v := range left {
		leftMap[v] = struct{}{}
	}

	for _, v := range right {
		if _, ok := leftMap[v]; !ok {
			return false
		}
	}

	return true
}
