import type { BossSkillDefinition, BossSkillGroup } from './bossSkillReminder';

// Source notes and unresolved mappings: docs/boss-skill-timing-20261203.md
// and docs/boss-skill-reminders.md. Keep each action to a short sentence.
// Keep descriptions about visible actions; do not infer exclusive animations
// from the skill name or turn an unverified candidate into a promised warning.
const actions: Record<number, { label: string; description: string }> = {
    20002: { label: '近身重击', description: '蓄力后近身重击目标。' },
    22001: { label: '周身旋转攻击', description: '原地旋转，扫击周围目标。' },
    30102: { label: '连续落雷', description: '锁定目标，连续落下雷电。' },
    30105: { label: '持续雷电', description: '持续施法，用雷电攻击目标。' },
    30201: { label: '小火弹', description: '向目标发射小型火焰弹。' },
    30202: { label: '大火球爆炸', description: '发射大火球，落地后范围爆炸。' },
    30301: { label: '冰弹', description: '向目标发射冰属性弹体。' },
    30302: { label: '冻结后爆裂', description: '冰冻目标，随后爆裂并波及周围。' },
    30480: { label: '移动中施法', description: '进入可边移动边准备魔法的状态。' },
    30481: { label: '快速准备魔法', description: '进入快速准备下一次魔法的状态。' },
    52301: { label: '持斧旋转', description: '持斧快速转圈，攻击周围目标。' },
    52304: { label: '远距离追击', description: '朝远处目标发动追击。' },
    52305: { label: '拳套二连击', description: '使用拳套连续攻击两次。' },
    52306: { label: '突进升龙', description: '冲到目标身边，接升龙攻击。' },
    52356: { label: '远程矿物吐息', description: '朝远处目标喷出矿物化吐息。' },
    52357: { label: '强烈矿物吐息', description: '蓄力后朝远处喷出更强的矿物化吐息。' },
    52358: { label: '连续跳跃后冲锋', description: '连续跳向目标，最后旋转并冲锋。' },
    52359: { label: '跳起砸地', description: '跃起后落下，攻击目标附近的区域。' },
    52360: { label: '朝目标狂奔', description: '朝目标方向快速奔袭。' },
    52362: { label: '矿石共鸣阶段', description: '矿石释放能量，形成共鸣和屏障。' },
    52401: { label: '光环射线', description: '光环连线锁定目标，蓄力后发射射线。' },
    52402: { label: '红圈蓄满爆炸', description: '目标脚下出现红圈，蓄满后爆炸。' },
    52403: { label: '转圈撒羽毛', description: '原地转圈，同时向外散射羽毛。' },
    52404: { label: '飞天砸地', description: '蓄力升空后砸向远处目标，落点有范围提示。' },
    52405: { label: '后撤撒羽毛', description: '快速后退，沿途撒下羽毛攻击。' },
    52406: { label: '翅膀连续挥击', description: '边向前移动，边用翅膀连续攻击。' },
    52407: { label: '环绕球', description: '召出环绕球，向外扩散后爆炸。' },
    52408: { label: '召唤光环', description: '召出安乐碎片，形成场上的光环。' },
    52409: { label: '光环连线', description: '光环与玩家连线，连线上有持续伤害。' },
    52410: { label: '重叠圆形区域', description: '光环带着圆形区域旋转，部分区域重叠。' },
    52411: { label: '点名飞扑', description: '出现中央漩涡和旋转红球，随后点名飞扑。' },
    52418: { label: '直线连爆', description: '沿直线区域连续引发爆炸。' },
    52419: { label: '分裂龙卷风', description: '放出旋风，移动过程中继续分裂。' },
    52420: { label: '球体光束织网', description: '放出能量球，以光束连成攻击网。' },
    52421: { label: '分身换位放光束', description: '依次换位到分身处放光束，最后发动大范围攻击。' },
    52422: { label: '污染圆形区域', description: '生成圆形污染区，进入后持续受伤。' },
    52423: { label: '依次点名光束', description: '依次点名队员，朝目标发射光束。' },
};

export function bossSkillAction(skill: BossSkillDefinition) {
    return actions[skill.id];
}

export function bossSkillTiming(boss: BossSkillGroup, skill: BossSkillDefinition): string {
    if (skill.existingMechanic) return '使用已有机制提醒。';
    if (boss.key === 'vertrag' && [52300, 52301, 52302, 52304, 52305, 52306].includes(skill.id)) {
        if (skill.id === 52305) return '从第一下挥拳前的动作开始计时；目前只能提前约 0.1 秒。';
        if (skill.id === 52304) return '从追击准备开始计时；当前样本较少，仍需实战核对。';
        return '从准备动作开始计时，0 秒立即提示；同轮的连击和收尾不会重复启动。';
    }
    if (boss.key === 'glas-ultimate' && [52153, 52154, 52155, 52156].includes(skill.id)) {
        return '深渊形态从准备动作开始计时；其他形态沿用已识别的执行消息。';
    }
    if (boss.key === 'perlon' && skill.id === 52418) {
        return '从直线攻击的蓄力／方向预告开始计时，0 秒立即提示。';
    }
    if ((boss.key === 'miel' || boss.key === 'miel-remorse') && [52403, 52406].includes(skill.id)) {
        return skill.id === 52403 ? '从旋转蓄力开始计时，0 秒立即提示。' : '从连续挥翅的第一段准备开始计时，后续挥击不重复启动。';
    }
    if ((boss.key === 'miel' || boss.key === 'miel-remorse') && (skill.id === 52402 || skill.id === 52404)) {
        return skill.id === 52404
            ? '升空蓄力／落点预告开始时计时，0 秒立即提示；不再等落地。'
            : '准备动作开始时计时，0 秒立即提示；不再等爆炸命中。';
    }
    if (boss.key === 'brontas' && [52351, 52352, 52353, 52354, 52355, 52356, 52358, 52359, 52360].includes(skill.id)) {
        return '优先从技能起手计时，缺失时使用首段执行。';
    }
    if ([30480, 30481, 52302, 52307, 52408, 52410, 52412, 52413, 52417].includes(skill.id)) {
        return '候选技能：尚未验证可用的独立提醒信号。';
    }
    return '从已识别的起手或首段执行计时，可能在攻击出伤时才提示；尚未逐项校准。';
}
