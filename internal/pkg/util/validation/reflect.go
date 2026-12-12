package validation

import (
	"context"
	"reflect"
	"strings"

	"k8s.io/klog/v2"
)

func GetValidateFuncs(v any) map[string]reflect.Value {
	funcs := make(map[string]reflect.Value)
	typeOf := reflect.TypeOf(v)
	valueOf := reflect.ValueOf(v)
	for m := range typeOf.Methods() {
		m := m
		val := valueOf.MethodByName(m.Name)
		if !val.IsValid() {
			continue
		}

		if !strings.HasPrefix(m.Name, "Validate") {
			continue
		}

		typ := val.Type()
		if typ.NumIn() != 2 || typ.NumOut() != 1 {
			continue
		}

		if typ.In(0) != reflect.TypeFor[context.Context]() {
			continue
		}

		if typ.In(1).Kind() != reflect.Pointer {
			continue
		}

		vName := typ.In(1).Elem().Name()
		if m.Name != ("Validate" + vName) {
			continue
		}

		if typ.Out(0) != reflect.TypeFor[error]() {
			continue
		}

		klog.V(4).InfoS("Register validator", "validator", vName)
		funcs[vName] = val
	}

	return funcs
}
