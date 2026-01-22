package oss

type Config struct {
	SignURLCacheTime int    `yaml:"SignURLCacheTime"`
	BucketPath       string `yaml:"BucketPath"`
	BucketName       string `yaml:"BucketName"`
	AccessKeyId      string `yaml:"AccessKeyId"`
	Endpoint         string `yaml:"Endpoint"`
	AccessKeySecret  string `yaml:"AccessKeySecret"`
}
