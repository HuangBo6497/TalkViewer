//package redis
//
//import (
//	"GopherAI/config"
//	"context"
//	"strconv"
//	"strings"
//	"time"
//
//	"github.com/go-redis/redis/v8"
//)
//
//var Rdb *redis.Client
//
//var ctx = context.Background()
//
//func Init() {
//	conf := config.GetConfig()
//	host := conf.RedisConfig.RedisHost
//	port := conf.RedisConfig.RedisPort
//	password := conf.RedisConfig.RedisPassword
//	db := conf.RedisDb
//	addr := host + ":" + strconv.Itoa(port)
//
//	Rdb = redis.NewClient(&redis.Options{
//		Addr:     addr,
//		Password: password,
//		DB:       db,
//	})
//
//}
//
//func SetCaptchaForEmail(email, captcha string) error {
//	key := GenerateCaptcha(email)
//	expire := 2 * time.Minute
//	return Rdb.Set(ctx, key, captcha, expire).Err()
//}
//
//func CheckCaptchaForEmail(email, userInput string) (bool, error) {
//	key := GenerateCaptcha(email)
//
//	storedCaptcha, err := Rdb.Get(ctx, key).Result()
//	if err != nil {
//		if err == redis.Nil {
//
//			return false, nil
//		}
//
//		return false, err
//	}
//
//	if strings.EqualFold(storedCaptcha, userInput) {
//
//		// 验证成功后删除 key
//		if err := Rdb.Del(ctx, key).Err(); err != nil {
//
//		} else {
//
//		}
//		return true, nil
//	}
//
//	return false, nil
//}

package redis

import (
	"GopherAI/config"
	"context"
	"fmt"
	"strconv"
	"time"

	goredis "github.com/go-redis/redis/v8"
)

var Rdb *goredis.Client
var ctx = context.Background()

func Init() {
	conf := config.GetConfig()
	host := conf.RedisConfig.RedisHost
	port := conf.RedisConfig.RedisPort
	password := conf.RedisConfig.RedisPassword
	db := conf.RedisDb
	addr := host + ":" + strconv.Itoa(port)

	Rdb = goredis.NewClient(&goredis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
}

//
//func GenerateCaptcha(email string) string {
//	return fmt.Sprintf(config.Defau ltRedisKeyConfig.CaptchaPrefix, email)
//}

func SetCaptchaForEmail(email, captcha string) error {
	key := GenerateCaptcha(email)
	expire := 2 * time.Minute
	return Rdb.Set(ctx, key, captcha, expire).Err()
}

var checkAndDeleteCaptchaScript = goredis.NewScript(`
local val = redis.call("GET", KEYS[1])
if not val then
   return 0
end

if string.lower(val) == string.lower(ARGV[1]) then
   redis.call("DEL", KEYS[1])
   return 1
end

return -1
`)

func CheckCaptchaForEmail(email, userInput string) (bool, error) {
	key := GenerateCaptcha(email)

	res, err := checkAndDeleteCaptchaScript.Run(ctx, Rdb, []string{key}, userInput).Result()
	if err != nil {
		return false, err
	}

	code, ok := res.(int64)
	if !ok {
		return false, fmt.Errorf("unexpected lua result type: %T", res)
	}

	switch code {
	case 1:
		return true, nil
	case 0:
		return false, nil // key 不存在，可能过期或已被消费
	case -1:
		return false, nil // 验证码错误
	default:
		return false, fmt.Errorf("unexpected lua result value: %d", code)
	}
}
