package main

import (
	"docchat/ai"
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
	ai *ai.Client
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

type Prompt struct{
	Message string `json:"message"`
}


func (s *Server) ask(w http.ResponseWriter, r *http.Request){
	var msg Prompt;
	idStr:=r.PathValue("id")
	id,err:=strconv.Atoi(idStr)
	if err!=nil{
		http.Error(w,"id should be valid number",http.StatusBadRequest)
		return
	}
	err=json.NewDecoder(r.Body).Decode(&msg)
	if err!=nil{
		http.Error(w,"failed to decode json body",http.StatusBadRequest)
		return
	}

	doc,err:=s.docs.ListOne(id)
	if err!=nil{
		errorMessage:=fmt.Sprintf("failed to get doc: %v",err)
		http.Error(w,errorMessage,http.StatusBadRequest)
		return
	}
	res,err:=s.ai.Ask("You are a helpful assistant. Answer questions based only on the following document:\n\n" + doc.Content,msg.Message)

	if err!=nil{
		errorMessage:=fmt.Sprintf("failed to get response : %v",err)
		http.Error(w,errorMessage,http.StatusBadGateway)
		return
	}
	
	err=json.NewEncoder(w).Encode(res)
	if err!=nil{
		http.Error(w,"failed to encode",http.StatusInternalServerError)
		return
	}
}