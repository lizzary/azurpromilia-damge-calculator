// Package kibo lists selectable Kibo cards. Each species lives in its own subpackage.
package kibo

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/amaerdiya"
	"azurpromilia/kibo/biyulinglong"
	"azurpromilia/kibo/dianjutang"
	"azurpromilia/kibo/fengyishijiu"
	"azurpromilia/kibo/heibaiwuan"
	"azurpromilia/kibo/jingjingying"
	"azurpromilia/kibo/juedouxi"
	"azurpromilia/kibo/keruixia"
	"azurpromilia/kibo/kukuerke"
	"azurpromilia/kibo/leiguanmao"
	"azurpromilia/kibo/liaoyanchilong"
	"azurpromilia/kibo/lierankuangsha"
	"azurpromilia/kibo/liuguangjinmiexingmiao"
	"azurpromilia/kibo/liyahu"
	"azurpromilia/kibo/luoxingmao"
	"azurpromilia/kibo/luoyilai"
	"azurpromilia/kibo/menghuajiuwei"
	"azurpromilia/kibo/mokongqiu"
	"azurpromilia/kibo/qieyingzhiyi"
	"azurpromilia/kibo/rongxinbulini"
	"azurpromilia/kibo/sanjiaoxi"
	"azurpromilia/kibo/sencailingdie"
	"azurpromilia/kibo/senfufu"
	"azurpromilia/kibo/sirong"
	"azurpromilia/kibo/suibingtu"
	"azurpromilia/kibo/tiezongbazhu"
	"azurpromilia/kibo/tingyushou"
	"azurpromilia/kibo/tuotuolong"
	"azurpromilia/kibo/xingyunyiou"
	"azurpromilia/kibo/yanzongbazhu"
	"azurpromilia/kibo/yinbawa"
	"azurpromilia/kibo/zuanshanxi"
)

func Cards() map[string]combat.Accessory {
	cards := make(map[string]combat.Accessory)
	for _, card := range []combat.Accessory{
		amaerdiya.Kibo,
		biyulinglong.Kibo,
		dianjutang.Kibo,
		fengyishijiu.Kibo,
		heibaiwuan.Kibo,
		jingjingying.Kibo,
		juedouxi.Kibo,
		keruixia.Kibo,
		kukuerke.Kibo,
		leiguanmao.Kibo,
		liaoyanchilong.Kibo,
		lierankuangsha.Kibo,
		liuguangjinmiexingmiao.Kibo,
		liyahu.Kibo,
		luoxingmao.Kibo,
		luoyilai.Kibo,
		menghuajiuwei.Kibo,
		mokongqiu.Kibo,
		qieyingzhiyi.Kibo,
		rongxinbulini.Kibo,
		sanjiaoxi.Kibo,
		sencailingdie.Kibo,
		senfufu.Kibo,
		sirong.Kibo,
		suibingtu.Kibo,
		tiezongbazhu.Kibo,
		tingyushou.Kibo,
		tuotuolong.Kibo,
		xingyunyiou.Kibo,
		yanzongbazhu.Kibo,
		yinbawa.Kibo,
		zuanshanxi.Kibo,
	} {
		cards[card.Definition.ID] = card
	}
	return cards
}
