package main

import "fmt"

// 1. 核心数据容器：角色/怪物实体
type Entity struct {
	Name       string
	HP         int
	Armor      int  // 护甲
	MagicRes   int  // 魔抗
	Invincible bool // 是否无敌
}

// =========================================================
// 2. 变化的部分：定义签名一致的伤害计算公式（私有函数）
// =========================================================

// 物理伤害公式：扣除护甲减免
func calcPhysical(rawDamage int, target *Entity) int {
	dmg := rawDamage - target.Armor
	if dmg < 1 {
		return 1 // 保底1点伤害
	}
	return dmg
}

// 魔法伤害公式：扣除魔抗减免
func calcMagic(rawDamage int, target *Entity) int {
	dmg := rawDamage - target.MagicRes
	if dmg < 1 {
		return 1
	}
	return dmg
}

// 真实伤害公式：无视一切防御
func calcTrue(rawDamage int, target *Entity) int {
	return rawDamage
}

// =========================================================
// 3. 不变的部分：通用的底层结算管线（私有函数）
// =========================================================
func applyDamage(attacker, target *Entity, rawDamage int, calcFunc func(int, *Entity) int) {
	// 公共前置检查：死亡或无敌不结算
	if target.HP <= 0 {
		return
	}
	if target.Invincible {
		fmt.Printf("[战斗日志] %s 处于无敌状态，免疫了 %s 的攻击！\n", target.Name, attacker.Name)
		return
	}

	// 核心差异点：调用传进来的具体公式函数
	finalDamage := calcFunc(rawDamage, target)

	// 公共扣血逻辑
	target.HP -= finalDamage
	if target.HP < 0 {
		target.HP = 0
	}

	// 公共广播（模拟给周围玩家发飘字）
	fmt.Printf("[广播飘字] %s 对 %s 造成了 %d 点伤害，%s 剩余血量: %d\n",
		attacker.Name, target.Name, finalDamage, target.Name, target.HP)

	// 公共死亡判定
	if target.HP == 0 {
		fmt.Printf("[系统事件] %s 被 %s 击杀，开始生成战利品掉落！\n", target.Name, attacker.Name)
	}
}

// =========================================================
// 4. 对外暴露的语义化接口（公开函数）
// =========================================================

func DealPhysicalDamage(attacker, target *Entity, rawDamage int) {
	applyDamage(attacker, target, rawDamage, calcPhysical)
}

func DealMagicDamage(attacker, target *Entity, rawDamage int) {
	applyDamage(attacker, target, rawDamage, calcMagic)
}

func DealTrueDamage(attacker, target *Entity, rawDamage int) {
	applyDamage(attacker, target, rawDamage, calcTrue)
}

func main() {
	hero := &Entity{Name: "剑圣", HP: 100}
	boss := &Entity{Name: "炎魔", HP: 100, Armor: 30, MagicRes: 10}

	DealPhysicalDamage(hero, boss, 50) // 扣 50-30 = 20 血
	DealMagicDamage(hero, boss, 50)    // 扣 50-10 = 40 血
	DealTrueDamage(hero, boss, 50)     // 扣 50 血 -> 直接触发击杀掉落
}