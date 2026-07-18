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
	documents map[int]Document
	nextID int
	mu sync.Mutex
}

func (d *DocumentList) Load(document []Document){
	d.mu.Lock()
	defer d.mu.Unlock()
	d.documents=make(map[int]Document)
	id:=0
	for _,docs:=range document{
		if docs.ID>id{
			id=docs.ID
		}
		d.documents[docs.ID]=docs
	}
	d.nextID=id;
}

func (d *DocumentList) Add(content string,filename string) Document{
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.documents==nil{
		d.documents=make(map[int]Document,0)
	}
	d.nextID+=1;
	document_to_add:=Document{ID: d.nextID,Content: content, Filename: filename}
	d.documents[d.nextID]=document_to_add
	return document_to_add
}

func (d *DocumentList) Delete(id int) error{
	d.mu.Lock()
	defer d.mu.Unlock()
	if _,exists:=d.documents[id];!exists{
		return fmt.Errorf("id: %d, not found",id)
	}
	delete(d.documents,id)
	return nil
}

func (d *DocumentList) List() [] Document{
	d.mu.Lock()
	defer d.mu.Unlock()
	list:=make([]Document,0,len(d.documents))
	for _,doc:=range d.documents{
		list=append(list, doc)
	}
	return list
}

func (d *DocumentList) ListOne(id int) (Document, error){
	d.mu.Lock()
	defer d.mu.Unlock()
	if _,exists:=d.documents[id];!exists{
		return Document{}, fmt.Errorf("document with id %d not found",id)
	}
	return d.documents[id],nil
}


