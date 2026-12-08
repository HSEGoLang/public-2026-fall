//go:build !solution

package illegal

func SetPrivateField(obj interface{}, name string, value interface{}) {
	_, _, _ = obj, name, value

	panic("TODO: implement SetPrivateField")
}
