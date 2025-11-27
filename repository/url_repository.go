package repository

import (
	"time"
	"url-shortner/database"
	models "url-shortner/models/entites"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type URLRespository struct{
	RedisClient *redis.Client
	pgDB *gorm.DB
}

func NewRepository(redis *redis.Client,pg *gorm.DB)(*URLRespository){
	return &URLRespository{
		RedisClient: redis,
		pgDB: pg,
	}
}

func (r *URLRespository) Save(url *models.URL)error{
	return r.pgDB.Save(url).Error
}


func (r *URLRespository)GetByURL(url string)(*models.URL,error){

	var urlModel models.URL

	err:=r.pgDB.Where("original_url=?",url).First(&urlModel).Error

	if err!=nil{
		return nil,err
	}


	return &urlModel,nil
}


func(r *URLRespository)GetURLFromCode(code string)(*models.URL,error){
	value,err:= r.RedisClient.Get(database.Ctx,code).Result()
	

	// URL Found in Cache
	if err==nil{
		return &models.URL{
			Original_URL: value,
			Short_code:code,
		},nil
	}

	// URL isn't found in the Cache So we will get it from the DB then assign it into cache

	//1-read form postgres
	var url models.URL

	err=r.pgDB.Where("short_code=?",code).First(&url).Error

	if err!=nil{
		return nil,err
	}

	//2-assign to cache asynchronously to improve concurrency, as caching doesn't block the response
	go func() {
		r.RedisClient.Set(database.Ctx, code, url.Original_URL, 10*time.Hour)
	}()

	return &url, nil

}

func (r *URLRespository)IncrementVisits(code string) error{
	var url models.URL

	err := r.pgDB.Where("short_code=?", code).First(&url).Error
	if err != nil {
		return err
	}

	url.Visits += 1

	return r.pgDB.Save(&url).Error
}


func (r *URLRespository)GetVisitsFromCode(code string)(*models.URL,error){

	var urlModel models.URL

	err:=r.pgDB.Where("short_code=?",code).First(&urlModel).Error

	if err!=nil{
		return nil,err
	}

	return &urlModel,nil
}