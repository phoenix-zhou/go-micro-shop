package models

//验证码属性: https://captcha.mojotv.cn/
import (
	"context"
	"github.com/prometheus/common/log"
	pbCaptcha "goshop/proto/captcha"
)

//调用获取验证码微服务
func MakeCaptcha(height int, width int, length int) (string, string, error) {
	// Create client: 这里的服务名称需要和服务端注册的名称一致
	captchaClient := pbCaptcha.NewCaptchaService("captcha", CaptchaClient)
	// Call service: 创建连接captcha微服务的连接,并传递参数,
	//该方法最终是请求server端handler中的captcha.go中的MakeCaptcha方法
	rsp, err := captchaClient.MakeCaptcha(context.Background(), &pbCaptcha.MakeCaptchaRequest{
		Height:     int32(height),  //验证码高度
		Width:     int32(width),  //验证码宽度
		Length:     int32(length),  //验证码长度
	})
	//判断是否获取成功
	if err != nil {
		log.Fatal(err)
	}
	//记录log
	log.Info(rsp)
	//返回
	return rsp.Id, rsp.B64S, err
}

//调用校验验证码微服务
func VerifyCaptcha(id string, VerifyValue string) bool {
	// Create client: 这里的服务名称需要和服务端注册的名称一致
	captchaClient := pbCaptcha.NewCaptchaService("captcha", CaptchaClient)
	// Call service: 创建连接captcha微服务的连接,并传递参数,
	//该方法最终是请求server端handler中的captcha.go中的VerifyCaptcha方法
	rsp, err := captchaClient.VerifyCaptcha(context.Background(), &pbCaptcha.VerifyCaptchaRequest{
		Id:     id,  //验证码Id
		VerifyValue:     VerifyValue,  //验证码
	})
	//判断是否获取成功
	if err != nil {
		log.Fatal(err)
	}
	//记录log
	log.Info(rsp)
	//返回
	return rsp.VerifyResult
}
