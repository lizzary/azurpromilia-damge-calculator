// Package kibo lists selectable Kibo cards. Each species lives in its own subpackage.
package kibo

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/amaerdiya"
	"azurpromilia/kibo/biyulinglong"
	"azurpromilia/kibo/fengyishijiu"
	"azurpromilia/kibo/juedouxi"
	"azurpromilia/kibo/keruixia"
	"azurpromilia/kibo/kukuerke"
	"azurpromilia/kibo/leiguanmao"
	"azurpromilia/kibo/liaoyanchilong"
	"azurpromilia/kibo/menghuajiuwei"
	"azurpromilia/kibo/qieyingzhiyi"
	"azurpromilia/kibo/rongxinbulini"
	"azurpromilia/kibo/sencailingdie"
	"azurpromilia/kibo/tiezongbazhu"
	"azurpromilia/kibo/tuotuolong"
	"azurpromilia/kibo/xingyunyiou"
	"azurpromilia/kibo/yanzongbazhu"
	"azurpromilia/kibo/yinbawa"
)

func Cards() map[string]combat.Accessory {
	cards := make(map[string]combat.Accessory)
	for _, card := range []combat.Accessory{
		amaerdiya.Kibo,
		biyulinglong.Kibo,
		fengyishijiu.Kibo,
		juedouxi.Kibo,
		keruixia.Kibo,
		kukuerke.Kibo,
		leiguanmao.Kibo,
		liaoyanchilong.Kibo,
		menghuajiuwei.Kibo,
		qieyingzhiyi.Kibo,
		rongxinbulini.Kibo,
		sencailingdie.Kibo,
		tiezongbazhu.Kibo,
		tuotuolong.Kibo,
		xingyunyiou.Kibo,
		yanzongbazhu.Kibo,
		yinbawa.Kibo,
	} {
		cards[card.Definition.ID] = card
	}
	return cards
}
