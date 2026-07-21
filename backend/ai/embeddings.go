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


type EmbeddingClient struct{
	apiKey string
	url string
	model string
}

type EmbedBody struct{
	Input []string `json:"input"`
	Model string `json:"model"`
	InputType string `json:"input_type"`
}

type EmbeddingData struct {
	Object  string    `json:"object"`
	Embedding []float64 `json:"embedding"`
	Index   int       `json:"index"`
}

type EmbedResponse struct {
	Object string          `json:"object"`
	Data   []EmbeddingData `json:"data"`
	Model  string          `json:"model"`
}

func  NewEmbeddingClient(apiKey string,url string, model string) *EmbeddingClient{
	if model == "" {
		model = "voyage-2"
	}
	return &EmbeddingClient{apiKey: apiKey, url: url, model: model}
}


func (e *EmbeddingClient) Embed(texts []string,inputType string)([][]float64,error){
	url:=e.url
	ctx,cancel:=context.WithTimeout(context.Background(),60*time.Second)
	defer cancel()
	embedBody:=EmbedBody{Input: texts,Model: e.model,InputType: inputType}
	jsonBytes,err:=json.Marshal(embedBody)
	if err!=nil{
		return [][]float64{},fmt.Errorf("failed to marshal: %w",err)
	}
	req,err:=http.NewRequestWithContext(ctx,"POST",url,bytes.NewBuffer(jsonBytes))
	if err!=nil{
		return [][]float64{},fmt.Errorf("http error: %w",err)
	}

	req.Header.Set("Content-Type","application/json")
	req.Header.Set("Authorization",fmt.Sprintf("Bearer %s",e.apiKey)) 

	resp,err:=http.DefaultClient.Do(req)
	if err!=nil{
		return [][]float64{},fmt.Errorf("http request  failed: %w",err)
	}
	defer resp.Body.Close()
	if resp.StatusCode!=http.StatusOK{
		errorBody,_:=io.ReadAll(resp.Body)
		return  [][]float64{},fmt.Errorf("api returned error status %d: %s",resp.StatusCode,string(errorBody))
	}
	bodyBytes,err:=io.ReadAll(resp.Body)
	if err!=nil{
		return [][]float64{},fmt.Errorf("failed to read response body: %w",err)
	}
	var embedResp EmbedResponse
	if err:=json.Unmarshal(bodyBytes,&embedResp);err!=nil{
		return [][]float64{},fmt.Errorf("failed to decode response: %w",err)
	}

	result:=make([][]float64,len(embedResp.Data))
	for _,d := range embedResp.Data{
		result[d.Index]=d.Embedding
	}
	return result,nil

}