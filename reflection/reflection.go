package reflection

import "reflect"
func walk(x interface{}, fn func(input string)) {
	val := getValue(x)

    walkval := func(value reflect.Value) {
        walk(value.Interface(), fn)
    }

	switch val.Kind() {
	case reflect.String:
        fn(val.String())
    case reflect.Struct:
        for i:= 0;i< val.NumField();i++ {
            walkval(val.Field(i))
        }
    case reflect.Slice, reflect.Array:
        for i:=0;i<val.Len();i++ {
            walkval(val.Index(i))
        }
    case reflect.Map:
        for _, key := range val.MapKeys() {
            walkval(val.MapIndex(key))
        }
    case reflect.Chan:
        for {
            if v, ok := val.Recv(); ok {
                walkval(v)
            } else {
                break
            }
        }
    case reflect.Func:
        valFnResult := val.Call(nil)
        for _, res := range valFnResult {
            walkval(res)
        }
	}
}
func getValue(x interface{}) reflect.Value {
    val:= reflect.ValueOf(x)
    
    if val.Kind() == reflect.Pointer {
        val = val.Elem()
    }

    return val

}