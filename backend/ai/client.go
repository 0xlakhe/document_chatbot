package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct{
	apiKey string
	url string
	model string
}

type Body struct{
	Model string	`json:"model"`
	MaxToken int `json:"max_tokens"`
	System string	`json:"system"`
	Message []Message `json:"messages"`
}

type Message struct{
	Role string `json:"role"`
	Content string `json:"content"`
}


func NewClient(apiKey string, url string,model string) *Client{
	return &Client{apiKey: apiKey, url: url,model: model}
}
type Content struct{
	Type string `json:"type"`
	Text string `json:"text"`
}

type ResponseBody struct{
	Role string `json:"role"`
	Content []Content `json:"content"`
}

func (c *Client) Ask(systemPrompt, question string)(string,error){
	url:=c.url
	ctx,cancel:=context.WithTimeout(context.Background(),60*time.Second)
	defer cancel()
	msg:=Message{Role: "user",Content: question}
	bdy:=Body{Model: c.model,MaxToken: 1024,System: systemPrompt,Message: []Message{msg}}

	jsonBytes,err:=json.Marshal(bdy)
	if err!=nil{
		return "",fmt.Errorf("failed to marshal: %w",err)
	}
	req,err:=http.NewRequestWithContext(ctx,"POST",url,bytes.NewBuffer(jsonBytes))
	if err!=nil{
		return "",fmt.Errorf("http error: %w",err)
	}
	req.Header.Set("api-key",c.apiKey)
	req.Header.Set("Content-Type","application/json")
	
	resp,err:=http.DefaultClient.Do(req)
	if err!=nil{
		return "",fmt.Errorf("http request failed: %w",err)
	}
	defer resp.Body.Close()
	fmt.Println(resp)
	if resp.StatusCode!=http.StatusOK{
		errorBody,_:=io.ReadAll(resp.Body)
		return "",fmt.Errorf("API returned error status %d: %s",resp.StatusCode,string(errorBody))
	}
	bodyBytes,err:=io.ReadAll(resp.Body)
	if err!=nil{
		return "",fmt.Errorf("failed to read response body: %w",err)
	}
	var apiResponse ResponseBody
	err=json.Unmarshal(bodyBytes,&apiResponse)
	if err!=nil{
		return  "",fmt.Errorf("failed to parse Json response: %w. Raw body: %s", err,string(bodyBytes))
	}
	return apiResponse.Content[0].Text,nil
}