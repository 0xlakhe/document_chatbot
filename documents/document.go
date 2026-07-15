package documents

import (
	"fmt"
	"sync"
)

type Document struct{
	Filename string	`json:"filename"`
	Content string	`json:"content"`
	ID int	`json:"id"`
}

type DocumentList struct{
	documents []Document
	nextID int
	mu sync.Mutex
}

func (d *DocumentList) Load(document []Document){
	d.mu.Lock()
	defer d.mu.Unlock()
	id:=0
	for _,docs:=range document{
		if docs.ID>id{
			id=docs.ID
		}
	}
	d.nextID=id;
	d.documents=document
}

func (d *DocumentList) Add(content string,filename string) Document{
	d.mu.Lock()
	defer d.mu.Unlock()
	d.nextID+=1;
	document_to_add:=Document{ID: d.nextID,Content: content, Filename: filename}
	d.documents=append(d.documents, document_to_add)
	return document_to_add
}

func (d *DocumentList) Delete(id int) error{
	d.mu.Lock()
	defer d.mu.Unlock()
	for i,document:=range d.documents{
		if document.ID==id{
			d.documents=append(d.documents[:i],d.documents[i+1:]...)
			return nil
		}
	}
	return  fmt.Errorf("id: %d, not found", id)
}

func (d *DocumentList) List() [] Document{
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.documents==nil{
		return make([] Document, 0)
	}else{
		return d.documents
	}
}


