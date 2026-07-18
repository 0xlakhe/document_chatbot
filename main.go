package main

import (
	"context"
	"docchat/ai"
	"docchat/documents"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/signal"
	"time"
	"github.com/joho/godotenv"
)

func main(){
	if err:=godotenv.Overload();err!=nil{
		fmt.Println("warning: no .env file found")
	}
	apiKey:=os.Getenv("ANTHROPIC_API_KEY")	
	fmt.Println(apiKey)
	if apiKey==""{
		fmt.Println("fatal: ANTHROPIC_API_KEY not set")
		os.Exit(1)
	}
	url:=os.Getenv("URL")
	if url==""{
		fmt.Println("fatal: URL not set")
		os.Exit(1)
	}
	model:=os.Getenv("MODEL")
	if model==""{
		fmt.Println("fatal: Model not set")
		os.Exit(1)
	}
	chat:=ai.NewClient(apiKey,url,model);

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
	server:=Server{docs: docs,storage: storage,ai: chat}
	mux:=http.NewServeMux()
	mux.HandleFunc("GET /documents",server.listDocs)
	mux.HandleFunc("POST /documents",server.uploadHandler)
	mux.HandleFunc("DELETE /documents/{id}",server.deleteHandler)
	mux.HandleFunc("POST /documents/{id}/ask",server.ask)
	
	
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