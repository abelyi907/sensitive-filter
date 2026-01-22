/**
 * @Author: yinxi
 * @Date: 2023/8/28 13:48
 * @Description: JWT 封装，其中聚合了 Redis 存取
 *
 * Copyright (c) 2023 by MK Game Studio, All Rights Reserved.
 */
package jwt

import (
	"Server/framework/redis"
	"fmt"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/golang-jwt/jwt/v4"
	"time"
)

const TokenPrefix = "token"
const TokenExist = "exist"
const UserTypeMerchant = "merchant"              // 商户(一般开发者)
const UserTypeSpecialDevelop = "special_develop" // 特殊开发者
const UserTypeManager = "manager"                // 管理员

type Token struct {
	config Config
	redis  *redis.Redis
}

type UserClaims struct {
	UserName     string `json:"user_name"`
	Id           uint   `json:"id"`
	MerchantId   uint   `json:"merchant_id"`
	Type         string `json:"type"` // merchant 商户，manage 管理员
	Salt         string `json:"salt"`
	SubUserFlag  uint   `json:"sub_user_flag"`  // 是否是子账号标识 0:否 1:是
	ParentUserId uint   `json:"parent_user_id"` // 上级用户ID
	TimeStamp    int64  `json:"timestamp"`
	jwt.RegisteredClaims
}

func (t *Token) Setup(cfg Config, rds *redis.Redis) {
	t.config = cfg
	t.redis = rds
}

// 生成 TOKEN
func (t *Token) Generate(user UserClaims) (string, error) {
	// 设置过期时间
	expire := time.Now().Add(time.Duration(t.config.Expire) * time.Second)

	// 配置用户数据
	var claims = UserClaims{
		UserName:     user.UserName,
		Id:           user.Id,
		MerchantId:   user.MerchantId,
		Type:         user.Type,
		Salt:         user.Salt,
		SubUserFlag:  user.SubUserFlag,
		ParentUserId: user.ParentUserId,
		TimeStamp:    user.TimeStamp,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expire),
			Issuer:    t.config.Issuer,
		},
	}
	if err := claims.RegisteredClaims.Valid(); err != nil {
		return "", err
	}

	// 生成 TOKEN
	claims.ParentUserId = 0
	claims.SubUserFlag = 0
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := token.SignedString(t.getJwtSecret())
	if err != nil {
		return "", err
	}

	// 存入 Redis
	if err = t.Renewal(tokenStr, gconv.String(user)); err != nil {
		return "", err
	}

	return tokenStr, nil
}

// 验证 TOKEN
func (t *Token) Validate(tokenStr string) (bool, *UserClaims, error) {
	// 解构
	token, err := jwt.ParseWithClaims(tokenStr, &UserClaims{}, func(token *jwt.Token) (i any, err error) {
		return t.getJwtSecret(), nil
	})
	if err != nil {
		return false, nil, err
	}

	// 验证是否有效
	if claims, ok := token.Claims.(*UserClaims); ok && token.Valid {
		if err1 := claims.Valid(); err1 != nil {
			return false, nil, err1
		}

		// 验证是否过期
		key := t.getRedisKey(tokenStr)
		val, err2 := t.redis.Get(key)
		if err2 != nil {
			return false, nil, err2
		}
		entity := UserClaims{}
		err = gconv.Scan(val, &entity)
		if err != nil {
			return false, nil, err
		}
		claims.Id = entity.Id
		claims.Salt = entity.Salt
		claims.SubUserFlag = entity.SubUserFlag
		claims.ParentUserId = entity.ParentUserId
		claims.TimeStamp = entity.TimeStamp
		return true, claims, nil
	}

	return false, nil, nil
}

// 续期
func (t *Token) Renewal(tokenStr, val string) error {
	key := t.getRedisKey(tokenStr)
	if _, err := t.redis.Set(key, val, time.Duration(t.config.ReferExpire)*time.Second); err != nil {
		return err
	}
	return nil
}

// 获取秘钥
func (t *Token) getJwtSecret() []byte {
	return []byte(t.config.Secret)
}

// 获取 Redis 中的 key 名
func (t *Token) getRedisKey(tokenString string) string {
	return fmt.Sprintf("%s:%s:%s", TokenPrefix, t.config.Issuer, tokenString)
}
