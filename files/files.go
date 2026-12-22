package files

import (
	"fmt"
	"os"
)

type JsonDb struct {
	filename string
}

func (db *JsonDb) Read(name string) ([]byte, error) {
	data, err := os.ReadFile(name)
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	return data, nil
}

func (db *JsonDb) Write(content []byte) {
	file, err := os.Create(db.filename)
	if err != nil {
		fmt.Println(err)
	}
	_, err = file.Write(content)
	defer file.Close()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("Запись успешна")
}

func NewJsonDb(name string) *JsonDb {
	return &JsonDb{
		filename: name,
	}
}
