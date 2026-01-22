package limiter

import (
	"golang.org/x/time/rate"
	"sync"
	"time"
)

type Limiters struct {
	limiters *sync.Map
}

type Limiter struct {
	limiter *rate.Limiter
	lastGet time.Time // 上一次获取token的时间
	key     string
}

var GlobalLimiters = &Limiters{
	limiters: &sync.Map{},
}
var once = sync.Once{}

/*
令牌桶的限流算法
t 单位时间生成的令牌数，多少时间周期内产生一个令牌,比如：每2秒产生一个令牌: time.Second * 2
b 桶的大小，最多只能有多少个令牌
key 限流的标识,比如：ip地址（按ip限流）

用法:
l := LimitRate.New(time.Second * 2, 5, "111.111.111.111")

	if !l.Allow() {
		  return //不允许，就直接返回
	}
*/
func New(t time.Duration, b int, key string) *Limiter {
	once.Do(func() {
		go GlobalLimiters.clearLimiter()
	})
	keyLimiter := GlobalLimiters.getLimiter(rate.Every(t), b, key)
	return keyLimiter
}

func (ls *Limiters) getLimiter(r rate.Limit, b int, key string) *Limiter {

	limiter, ok := ls.limiters.Load(key)
	if ok {
		return limiter.(*Limiter)
	}

	l := &Limiter{
		limiter: rate.NewLimiter(r, b),
		lastGet: time.Now(),
		key:     key,
	}

	ls.limiters.Store(key, l)
	return l
}

// 清除过期的限流器
func (ls *Limiters) clearLimiter() {
	for {
		time.Sleep(1 * time.Minute)
		ls.limiters.Range(func(key, value interface{}) bool {
			// 超过1分钟
			if time.Now().Unix()-value.(*Limiter).lastGet.Unix() > 60 {
				ls.limiters.Delete(key)
			}
			return true
		})
	}
}

func (l *Limiter) Allow() bool {
	l.lastGet = time.Now()
	return l.limiter.Allow()
}
