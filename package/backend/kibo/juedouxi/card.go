package juedouxi

import "azurpromilia/kibo/public"

// 角斗重锤只有奇波攻击，角斗者、资深猎手也仅增强奇波自身。
var Kibo = public.AgainstBrokenTarget(definition, skillName, nil, "资深猎手", "brokenAttackPct", brokenAttack)
