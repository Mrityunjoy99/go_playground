package deepcopy

import (
	"encoding/json"
	"reflect"

	"github.com/jinzhu/copier"
	"github.com/mohae/deepcopy"
)

func DeepCopyCopier(src interface{}) interface{} {
	dst := reflect.New(reflect.TypeOf(src)).Interface()
	err := copier.Copy(dst, src)
	if err != nil {
		return nil
	}

	return dst
}

func DeepCopyMohae(src interface{}) interface{} {
	return deepcopy.Copy(src)
}

func DeepCopyNative(src interface{}) interface{} {
	jsonBytes, err := json.Marshal(src)
	if err != nil {
		return nil
	}

	var dst interface{}
	err = json.Unmarshal(jsonBytes, &dst)
	if err != nil {
		return nil
	}

	return dst
}
