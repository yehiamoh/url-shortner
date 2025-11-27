package services

import (
	"errors"
	"log"
	"regexp"
	models "url-shortner/models/entites"
	"url-shortner/repository"
	"url-shortner/utils"

	"gorm.io/gorm"
)


const urlRegex = `^https?://[^\s]+$`


var ErrorURLAlreadyExists=errors.New("URL already exists")




type URLService struct{
	URLResposity *repository.URLRespository
}



func NewURLService(repo *repository.URLRespository) *URLService{
	return &URLService{
		URLResposity: repo,
	}
}




func (s *URLService)SaveURLService(originalURL string) (*models.URL,error){
	b,_:=regexp.MatchString(urlRegex,originalURL)

	log.Println("Checking URL:", originalURL, "Matches:", b)
	if !b{
		return nil,errors.New("not a valid url format")
	}

	existingURL,err:=s.URLResposity.GetByURL(originalURL)

	if err!=nil && !errors.Is(err,gorm.ErrRecordNotFound){
		return nil,err
	}

	if existingURL!=nil{
		log.Println("Reusing existing short code:", existingURL.Short_code)
		return existingURL, nil
	}


	code:= utils.GenerateShortCode(originalURL)

	url := &models.URL{
		Original_URL: originalURL,
		Short_code: code,
	}

	return url,s.URLResposity.Save(url)
	
}



func(s *URLService)GetURLService(code string)(*models.URL,error){
	if code ==""{
		return nil,errors.New("not a valid code")
	}

	url,err:=s.URLResposity.GetURLFromCode(code)

	if err!=nil{
		return nil,err
	}

	// IncrementVisits is an I/O operation that doesn't affect the immediate response,
	// so we run it in a goroutine to improve concurrency and reduce response time.
	go func() {
		err := s.URLResposity.IncrementVisits(code)
		if err != nil {
			log.Println("Error incrementing visits:", err)
		}
	}()
	return url,nil
}

func(s *URLService)GetVisitsService(code string)(*models.URL,error){
	if code ==""{
		return nil,errors.New("not a valid code")
	}

	url,err:=s.URLResposity.GetVisitsFromCode(code)

	if err!=nil{
		return nil,err
	}
	return url,nil
}