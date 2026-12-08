package logger

import "github.com/mitchellh/mapstructure"

// LogOutput 定义日志输出
//  职责: output是为了构造writer
//  问题
//     addCaller 放在root中配置,或业务组合时
//     不理会zap.Option
type LogOutput struct {
    //------------sink---------------
    //日志名称, 输出格式LoggerName
    Name  string
    //类型file,console
    Type  string
    Level string
    //编码
    Encoder string
    //专用参数
    Params map[string]any

    //------------core过滤---------------
    //过滤规则
    Filter  *FilterRule
}

//Parameter 配置参数接口
type Parameter interface{
    SetDefault()
    Validate() error
}


//FilterRule 过滤规则
type FilterRule struct{
    //白名单
    AllowLoggerNames []string
    //黑名单
    DenyLoggerNames []string
}


//---------------------------------------
//  辅助函数
//---------------------------------------

//DecodeParam 解码
func DecodeParam(params map[string]any, p Parameter) error{
    p.SetDefault()
    if err := mapstructure.Decode(params, &p); err != nil {
        return err
    }
    if err := p.Validate(); err != nil {
        return err
    }
    return nil
}

