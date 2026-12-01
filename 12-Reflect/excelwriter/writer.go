//go:build !solution

package excelwriter

import "github.com/xuri/excelize/v2"

func New(f *excelize.File) Writer {
	_ = f

	panic("TODO: implement New")
}
