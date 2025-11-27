package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"url-shortner/config"
	"url-shortner/database"
	models "url-shortner/models/global"
	"url-shortner/repository"
	"url-shortner/services"
)




type App struct{
	service *services.URLService
}





func NewApp() (*App){
	configs:=config.LoadConfigs()

	redisClient:=database.ConnectToRedis(configs.RedisURL)
	pgDataBase:=database.ConnectToPostgres(configs.PostgreSQLURL)


	repo:=repository.NewRepository(redisClient,pgDataBase)

	service:=services.NewURLService(repo)

	return &App{
		service: service,
	}
}




func (a *App)ShortenURL(w http.ResponseWriter, r *http.Request) {
	
	
	type ShortenURLRequest struct{
		OriginalURL string `json:"url"`
	}		


	// ServerMux handle it 
	// if r.Method!=http.MethodPost{
	// 	http.Error(w,"Invalid Method",http.StatusMethodNotAllowed)
	// 	return
	// }

	var urlRequest ShortenURLRequest


	defer r.Body.Close()

   if  err:=json.NewDecoder(r.Body).Decode(&urlRequest);err!=nil{
		http.Error(w,"Error recieving the response body",http.StatusBadRequest)
		return
   	}


  	url,err:=a.service.SaveURLService(urlRequest.OriginalURL)
		if err!=nil{
			if errors.Is(err,services.ErrorURLAlreadyExists){
				http.Error(w,"UrL Exists",http.StatusConflict)
			}
		 log.Println("Error in saving the url service:",err)
 		 http.Error(w,"Error in saving the url: "+err.Error(),http.StatusInternalServerError)
 		return
	}

	response:= models.ApiResponse{
		Success: true,
		Message: "URL Saved Successfully",
		Data: map[string]any{
			"Short_Code":url.Short_code,
			"Original_url":url.Original_URL,
		},
	}


	jsonResponse,err:=json.Marshal(response)
	if err!=nil{
		http.Error(w,"Error",http.StatusInternalServerError)
	}

	w.Header().Set("Content-Type","application/json")
	w.Write(jsonResponse)

}




func (a *App)GetURLFromCode(w http.ResponseWriter,r *http.Request){
	code:=r.PathValue("code")

	if code==""{
		http.Error(w,"Bad Request please provide a valid code",http.StatusBadRequest)
		return
	}

	url,err:=a.service.GetURLService(code)

	if err!=nil{
		http.Error(w,"UnexpectedError: "+err.Error(),http.StatusBadRequest)
		return
	}

	http.Redirect(w,r,url.Original_URL,http.StatusPermanentRedirect)

}


func (a *App)GetVisits(w http.ResponseWriter,r *http.Request){
	code:=r.PathValue("code")

	if code==""{
		http.Error(w,"Bad Request please provide a valid code",http.StatusBadRequest)
		return
	}

	url,err:=a.service.GetVisitsService(code)

	if err!=nil{
		http.Error(w,"UnexpectedError: "+err.Error(),http.StatusBadRequest)
		return
	}

	response:=models.ApiResponse{
		Success: true,
		Message: "Visits retrieved successfully",
		Data: map[string]any{
			"short_code":url.Short_code,
			"orignal_url":url.Original_URL,
			"visits":url.Visits,
		},
	}

	jsonResponse,err:=json.Marshal(response)
		if err!=nil{
		http.Error(w,"Error",http.StatusInternalServerError)
	}

	w.Header().Set("Content-Type","application/json")
	w.Write(jsonResponse)

}