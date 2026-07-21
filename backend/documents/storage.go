package documents

import (
	"encoding/json"
	"fmt"
	"os"
)

type Storage interface{
	Save(docs []Document)error
	Load()([]Document,error)
}

type FileStorage struct{
	path string
}

func NewFile(name string) *FileStorage{
	return &FileStorage{path:name}
}

func (f *FileStorage) Save(docs []Document)error{
	res,err:=json.MarshalIndent(docs,"","  ")
	if err!=nil{
		return fmt.Errorf("marshaling tasks: %w",err)
	}
	err=os.WriteFile(f.path,res,0644)
	if err!=nil{
		return fmt.Errorf("writing file: %w",err)
	}
	return nil
}

func (f *FileStorage) Load()([]Document,error){
	byteData,err:=os.ReadFile(f.path)
	var docs []Document
	if err!=nil{
		return nil, fmt.Errorf("reading file: %w",err)
	}
	err=json.Unmarshal(byteData,&docs)
	if err!=nil{
		return nil,fmt.Errorf("unmarshalling tasks: %w",err)
	}
	return docs,nil
}
