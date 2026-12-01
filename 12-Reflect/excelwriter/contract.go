package excelwriter

// Writer записывает структуры и карты строками в единственный лист книги.
type Writer interface {
	WriteRow(r any) error
}
