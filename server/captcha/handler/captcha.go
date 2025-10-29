package handler

import (
	"captcha/models"
	pb "captcha/proto/captcha"
	"context"
	"github.com/mojocn/base64Captcha"
	"image/color"
)

//创建store,保存验证码的位置,默认为mem(内存中)单机部署,如果要布置多台服务器,则可以设置保存在redis中
//var store = base64Captcha.DefaultMemStore

//配置RedisStore, 保存验证码的位置为redis, RedisStore实现base64Captcha.Store接口
var store base64Captcha.Store = models.RedisStore{}

type Captcha struct{}

//获取验证码的方法
func (e *Captcha) MakeCaptcha(ctx context.Context, req *pb.MakeCaptchaRequest, rsp *pb.MakeCaptchaResponse) error {
	//实现业务逻辑代码
	//定义一个driver
	var driver base64Captcha.Driver
	//创建一个字符串类型的验证码驱动DriverString, DriverChinese :中文驱动
	driverString := base64Captcha.DriverString{
		Height:          int(req.Height),                                     //高度
		Width:           int(req.Width),                                    //宽度
		NoiseCount:      0,                                      //干扰数
		ShowLineOptions: 2 | 4,                                  //展示个数
		Length:          int(req.Length),                                      //长度
		Source:          "1234567890qwertyuioplkjhgfdsazxcvbnm", //验证码随机字符串来源
		BgColor: &color.RGBA{ // 背景颜色
			R: 3,
			G: 102,
			B: 214,
			A: 125,
		},
		Fonts: []string{"wqy-microhei.ttc"}, // 字体
	}
	driver = driverString.ConvertFonts()
	//生成验证码
	c := base64Captcha.NewCaptcha(driver, store)
	id, b64s, err := c.Generate()
	//把生成的验证码id,base64编码赋值给返回的rsp参数
	rsp.Id = id
	rsp.B64S = b64s

	return err
}

//校验验证码的方法
func (e *Captcha) VerifyCaptcha(ctx context.Context, req *pb.VerifyCaptchaRequest, rsp *pb.VerifyCaptchaResponse) error {
	// 参数说明: id 验证码id, verifyValue 验证码的值, true: 验证成功后是否删除原来的验证码
	if store.Verify(req.Id, req.VerifyValue, true) {
		rsp.VerifyResult = true  //校验成功
	} else {
		rsp.VerifyResult = false  //校验失败
	}
	return nil
}
