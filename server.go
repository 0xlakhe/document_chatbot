package main

import (
	"docchat/documents"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
)

type Server struct{
	docs *documents.DocumentList
	storage documents.Storage
}

func (s *Server) uploadHandler(w http.ResponseWriter, r *http.Request){
	file,header,err:=r.FormFile("file")
	if err!=nil{
		http.Error(w, "missing file", http.StatusBadRequest)
		return
	}
	defer file.Close()
	fmt.Println("received file:",header.Filename)
	data,err:=io.ReadAll(file)
	if err!=nil{
		http.Error(w,"failed reading file",http.StatusBadRequest)
		return
	}
	res:=s.docs.Add(string(data),header.Filename)
	err=s.storage.Save(s.docs.List())
	if err!=nil{
		http.Error(w,"failed to save file",http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(res)
}

func (s *Server) deleteHandler(w http.ResponseWriter, r *http.Request){
	idStr:=r.PathValue("id")
	id,err:=strconv.Atoi(idStr)
	if err!=nil{
		http.Error(w,"not a valid number",http.StatusBadRequest)
		return
	}
	err=s.docs.Delete(id)
	if err!=nil{
		http.Error(w,err.Error(),http.StatusNotFound)
		return
	}
	err=s.storage.Save(s.docs.List())
	if err!=nil{
		http.Error(w,"error saving data",http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode("deleted successfully")
}

func (s *Server) listDocs(w http.ResponseWriter, r *http.Request){
	allDocs:=s.docs.List()
	data,err:=json.MarshalIndent(allDocs,"","  ")
	if err!=nil{
		http.Error(w,"failed to encode tasks",http.StatusInternalServerError)
		return
	}
	w.Write(data)
}