package main

import (
	"context"
	"docchat/documents"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/signal"
	"time"
)

func main(){
	storage:=documents.NewFile("docs.json")
	docs:=&documents.DocumentList{}
	loaded,err:=storage.Load()
	if err!=nil{
		if !errors.Is(err,fs.ErrNotExist){
			fmt.Println("warning: could not load tasks:",err)
		}
	}else{
		docs.Load(loaded)
	}
	server:=Server{docs: docs,storage: storage}
	mux:=http.NewServeMux()
	mux.HandleFunc("GET /documents",server.listDocs)
	mux.HandleFunc("POST /documents",server.uploadHandler)
	mux.HandleFunc("DELETE /documents/{id}",server.deleteHandler)
	
	
	srv:=&http.Server{Addr: ":8080",Handler: mux}
	go func () {
		if err:=srv.ListenAndServe(); err!=nil && err!=http.ErrServerClosed{
			fmt.Println("server error:",err)
		}
	}()
	stop:=make(chan os.Signal,1)
	signal.Notify(stop,os.Interrupt)
	<-stop
	fmt.Println("shutting down...")
	ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
}