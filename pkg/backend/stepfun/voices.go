package stepfun

import (
	"context"

	"github.com/labstack/echo/v4"
	"github.com/moeru-ai/unspeech/pkg/backend/types"
	"github.com/samber/mo"
)

const (
	modelStepAudio3TTS  = "stepaudio-3-tts"
	modelStepAudio25TTS = "stepaudio-2.5-tts"
	modelStepTTS2       = "step-tts-2"
	modelStepTTSMini    = "step-tts-mini"
	defaultSampleRate   = 24000
)

var (
	languages = []types.VoiceLanguage{
		{Code: "zh-CN", Title: "Chinese"},
		{Code: "en", Title: "English"},
		{Code: "ja", Title: "Japanese"},
	}

	formats = []types.VoiceFormat{
		{Name: "MP3", Extension: ".mp3", MimeType: "audio/mpeg", SampleRate: defaultSampleRate, FormatCode: "mp3"},
		{Name: "WAV", Extension: ".wav", MimeType: "audio/wav", SampleRate: defaultSampleRate, FormatCode: "wav"},
		{Name: "FLAC", Extension: ".flac", MimeType: "audio/flac", SampleRate: defaultSampleRate, FormatCode: "flac"},
		{Name: "Opus", Extension: ".opus", MimeType: "audio/opus", SampleRate: defaultSampleRate, FormatCode: "opus"},
		{Name: "PCM", Extension: ".pcm", MimeType: "audio/L16", SampleRate: defaultSampleRate, FormatCode: "pcm"},
	}

	// voiceIDs follows the official voice list (官方音色清单).
	// The deprecated step-tts-vivid model is left out.
	// https://platform.stepfun.com/docs/zh/guides/developer/tts
	voiceIDs = []struct {
		ID     string
		Name   string
		Models []string
		Scene  string
	}{
		{"qingshunvsheng", "轻熟女声", []string{modelStepAudio3TTS}, "语音助手、客服与业务办理、视频配音、口播（解说、新闻）、自然对话"},
		{"tianrunnvsheng", "甜润女声", []string{modelStepAudio3TTS}, "语音助手、客服与业务办理、视频配音、自然对话"},
		{"qingjuannvsheng", "清隽女声", []string{modelStepAudio3TTS, modelStepAudio25TTS}, "语音助手、客服与业务办理、视频配音、口播（解说、新闻）、自然对话"},
		{"nuanxinlizi", "暖心栗子", []string{modelStepAudio3TTS}, "语音助手、客服与业务办理、视频配音、口播（解说、新闻）、自然对话"},
		{"xiaoyue", "小跃", []string{modelStepAudio3TTS, modelStepAudio25TTS}, "语音助手、客服与业务办理、教育与培训、情感陪伴、视频配音、电台/播客"},
		{"elegantgentle-female", "气质温婉", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2, modelStepTTSMini}, "客服与业务办理、口播（解说、新闻）、教育与培训、情感陪伴"},
		{"livelybreezy-female", "活力轻快", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2, modelStepTTSMini}, "情感陪伴、教育与培训、营销"},
		{"kailangqingnian", "开朗青年", []string{modelStepAudio3TTS}, "语音助手、客服与业务办理、视频配音、口播（解说、新闻）、自然对话"},
		{"linjiagege", "邻家哥哥", []string{modelStepAudio3TTS}, "语音助手、客服与业务办理、视频配音、口播（解说、新闻）、自然对话"},
		{"zixinnansheng", "自信男声", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2}, "有声书、情感陪伴、教育与培训、营销、语音助手"},
		{"wenroushunv", "温柔熟女", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2, modelStepTTSMini}, "客服与业务办理、口播（解说、新闻）、教育与培训、语音助手、自然对话"},
		{"jingdiannvsheng", "经典女声", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2, modelStepTTSMini}, "客服与业务办理、情感陪伴"},
		{"tianmeinvsheng", "甜美女声", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2, modelStepTTSMini}, "情感陪伴、客服与业务办理、语音助手"},
		{"yinhejingling", "银河精灵", []string{modelStepAudio3TTS, modelStepAudio25TTS}, "客服与业务办理、语音助手"},
		{"qingchunshaonv", "清纯少女", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2, modelStepTTSMini}, "客服与业务办理、语音助手"},
		{"dushexiaoyu", "温和小宇", []string{modelStepAudio3TTS, modelStepAudio25TTS}, "口播（解说、新闻）、情感陪伴、客服与业务办理、教育与培训"},
		{"wenrounansheng", "温柔男声", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2, modelStepTTSMini}, "口播（解说、新闻）、情感陪伴、客服与业务办理、教育与培训"},
		{"wenrougongzi", "温柔公子", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2, modelStepTTSMini}, "情感陪伴、有声书、视频配音、电台/播客"},
		{"naishengtuanzi", "奶声团子", []string{modelStepAudio3TTS, modelStepAudio25TTS}, "语音助手、情感陪伴、有声书"},
		{"wenxiuxiaozhe", "文秀小哲", []string{modelStepAudio3TTS, modelStepAudio25TTS}, "语音助手、有声书、视频配音、口播（解说、新闻）"},
		{"chenwenxiaoyan", "沉稳小砚", []string{modelStepAudio3TTS, modelStepAudio25TTS}, "语音助手、有声书"},
		{"ruanmengzaizai", "软萌仔仔", []string{modelStepAudio3TTS, modelStepAudio25TTS}, "语音助手、有声书"},
		{"zhaoqixiaoduo", "朝气小多", []string{modelStepAudio3TTS, modelStepAudio25TTS}, "语音助手、自然对话"},
		{"boyinnansheng", "播音男声", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2, modelStepTTSMini}, "有声书、口播（解说、新闻）"},
		{"jilingshaonv", "机灵少女", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2, modelStepTTSMini}, "语音助手、口播（解说、新闻）、有声书"},
		{"linjiameimei", "邻家妹妹", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2, modelStepTTSMini}, "视频配音、口播（解说、新闻）、语音助手"},
		{"ruanmengnvsheng", "软萌女声", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2, modelStepTTSMini}, "情感陪伴、语音助手、视频配音、有声书"},
		{"yuanqishaonv", "元气少女", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2, modelStepTTSMini}, "情感陪伴、语音助手"},
		{"lengyanyujie", "冷艳御姐", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2, modelStepTTSMini}, "视频配音、有声书"},
		{"qinqienvsheng", "亲切女声", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2, modelStepTTSMini}, "口播（解说、新闻）、情感陪伴、语音助手、有声书"},
		{"wenrounvsheng", "温柔女声", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2, modelStepTTSMini}, "有声书、情感陪伴"},
		{"youyanvsheng", "优雅女声", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2, modelStepTTSMini}, "视频配音、有声书"},
		{"cixingnansheng", "磁性男声", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2, modelStepTTSMini}, "有声书、情感陪伴"},
		{"zhengpaiqingnian", "正派青年", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2, modelStepTTSMini}, "营销、有声书"},
		{"qingniandaxuesheng", "青年大学生", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2, modelStepTTSMini}, "口播（解说、新闻）、有声书"},
		{"ruyananshi", "儒雅男士", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2, modelStepTTSMini}, "情感陪伴、有声书、口播（解说、新闻）"},
		{"shenchennanyin", "深沉男音", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2, modelStepTTSMini}, "情感陪伴、有声书"},
		{"yuanqinansheng", "元气男声", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2, modelStepTTSMini}, "有声书、口播（解说、新闻）"},
		{"zhixingjiejie", "知性姐姐", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2, modelStepTTSMini}, "视频配音、口播（解说、新闻）、语音助手、有声书、情感陪伴"},
		{"shuangkuaijiejie", "爽快姐姐", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2, modelStepTTSMini}, "口播（解说、新闻）、语音助手"},
		{"tianfeifei", "田菲菲", []string{modelStepAudio3TTS, modelStepAudio25TTS}, "情感陪伴、有声书、视频配音"},
		{"xiaoyuer", "小鱼儿", []string{modelStepAudio3TTS, modelStepAudio25TTS}, "情感陪伴、有声书、视频配音"},
		{"sujinyan", "苏烬言", []string{modelStepAudio3TTS, modelStepAudio25TTS}, "视频配音、电台/播客"},
		{"linjiajiejie", "邻家姐姐", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2, modelStepTTSMini}, "口播（解说、新闻）、情感陪伴、语音助手、视频配音"},
		{"wenjingxuejie", "文静学姐", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2, modelStepTTSMini}, "口播（解说、新闻）、语音助手"},
		{"shuangkuainansheng", "爽快男声", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2}, "客服与业务办理、语音助手、口播（解说、新闻）"},
		{"huolinvsheng", "活力女声", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2}, "客服与业务办理、语音助手"},
		{"qinhenvsheng", "亲和女声", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2}, "客服与业务办理、语音助手"},
		{"ganliannvsheng", "干练女声", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2}, "客服与业务办理、语音助手"},
		{"xiaoqi", "小琪", []string{modelStepAudio3TTS, modelStepAudio25TTS}, "口播（解说、新闻）、视频配音"},
		{"shanghaifemale", "沪上阿姐", []string{modelStepAudio3TTS, modelStepAudio25TTS}, "口播（解说、新闻）、视频配音"},
		{"shanghaimale", "沪地阿哥", []string{modelStepAudio3TTS, modelStepAudio25TTS}, "口播（解说、新闻）、视频配音"},
		{"Lisa", "Lisa", []string{modelStepAudio3TTS, modelStepAudio25TTS}, "语音助手、有声书、视频配音、口播（解说、新闻）、自然对话"},
		{"Nick", "Nick", []string{modelStepAudio3TTS, modelStepAudio25TTS}, "语音助手、有声书、视频配音、口播（解说、新闻）、自然对话"},
		{"velvet-youth", "Julian", []string{modelStepAudio3TTS, modelStepAudio25TTS}, "语音助手、有声书、视频配音、口播（解说、新闻）、自然对话"},
		{"Jake", "Jake", []string{modelStepAudio3TTS, modelStepAudio25TTS}, "语音助手、有声书、视频配音、口播（解说、新闻）、自然对话"},
		{"Dacey", "Dacey", []string{modelStepAudio3TTS, modelStepAudio25TTS}, "语音助手、有声书、视频配音、口播（解说、新闻）、自然对话"},
		{"candid-girl", "Eira", []string{modelStepAudio3TTS, modelStepAudio25TTS}, "语音助手、有声书、视频配音、口播（解说、新闻）、自然对话"},
		{"noble-cast", "Jasper", []string{modelStepAudio3TTS, modelStepAudio25TTS}, "语音助手、有声书、视频配音、口播（解说、新闻）、自然对话"},
		{"vibrant-youth", "Rhys", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2}, "有声书、视频配音、语音助手"},
		{"lively-girl", "Chloe", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2}, "有声书、视频配音、语音助手"},
		{"soft-spoken-gentleman", "Owen", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2}, "情感陪伴、有声书"},
		{"magnetic-voiced-male", "Gideon", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2}, "有声书、视频配音"},
		{"energeticconfident-female", "Zoe", []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2, modelStepTTSMini}, "客服与业务办理、语音助手"},
		{"yingwennvsheng", "Clara", []string{modelStepAudio3TTS, modelStepAudio25TTS}, "有声书、视频配音、语音助手"},
		{"yingwennansheng", "Elias", []string{modelStepAudio3TTS, modelStepAudio25TTS}, "有声书、视频配音、语音助手"},
		{"Ethan", "Ethan", []string{modelStepAudio3TTS}, "有声书、视频配音、口播（解说、新闻）"},
		{"Edward", "Edward", []string{modelStepAudio3TTS, modelStepAudio25TTS}, "纪录片配音、有声书"},
		{"Emily", "Emily", []string{modelStepAudio3TTS, modelStepAudio25TTS}, "纪录片配音、有声书"},
		{"Kaye", "Kaye", []string{modelStepAudio3TTS, modelStepAudio25TTS}, "纪录片配音、有声书"},
		{"Matthew", "Matthew", []string{modelStepAudio3TTS, modelStepAudio25TTS}, "纪录片配音、有声书"},
		{"soft-girl", "Elowen", []string{modelStepAudio3TTS, modelStepAudio25TTS}, "有声书、电台/播客、自然对话"},
		{"Alfie", "Alfie", []string{modelStepAudio3TTS}, "语音助手、有声书、口播（解说、新闻）"},
	}
)

func ListVoices(_ context.Context) ([]types.Voice, error) {
	voices := make([]types.Voice, len(voiceIDs))
	for i, v := range voiceIDs {
		voices[i] = types.Voice{
			ID:               v.ID,
			Name:             v.Name,
			Description:      v.Scene,
			Labels:           map[string]any{"provider": "stepfun"},
			Tags:             splitSceneTags(v.Scene),
			Languages:        languages,
			Formats:          formats,
			CompatibleModels: v.Models,
		}
	}

	return voices, nil
}

func HandleVoices(c echo.Context, _ mo.Option[types.VoicesRequestOptions]) mo.Result[any] {
	voices, err := ListVoices(c.Request().Context())
	if err != nil {
		return mo.Err[any](err)
	}

	return mo.Ok[any](types.ListVoicesResponse{Voices: voices})
}

func splitSceneTags(scene string) []string {
	tags := make([]string, 0)
	start := 0

	for i, r := range scene {
		if r == '、' {
			if start < i {
				tags = append(tags, scene[start:i])
			}

			start = i + len(string(r))
		}
	}
	if start < len(scene) {
		tags = append(tags, scene[start:])
	}

	return tags
}
