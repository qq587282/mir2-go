# Mir2-Go 模块移植清单

本文档记录原始 Pascal 源码（`D:\code\mir2\Source`）与 Go 重写版本的模块对照关系，
用于跟踪移植进度与后续任务拆分。

约定：

- **状态**：`已完成` / `部分完成` / `未开始`
- 判定标准：协议收发、数据持久化、客户端可见行为三者与原始服务器一致才算「已完成」。
- 原始源码版本：`M2Engine/Grobal2.pas` 中 `HEROVERSION = 1`，因此协议结构按英雄版布局实现。

## 1. 总体进度

| 子系统 | 原始源码 | Go 实现 | 状态 |
| --- | --- | --- | --- |
| 登录流程（LoginGate/LoginSrv/SelGate/RunGate） | `LoginGate`、`LoginSrv`、`SelGate`、`RunGate` | `cmd/logingate`、`cmd/loginsrv`、`cmd/selserver`、`cmd/rungate`、`pkg/network` | 部分完成 |
| 协议编解码 | `Common/EncryptUnit.pas`、`Grobal2.pas` | `pkg/protocol` | 部分完成 |
| 数据库服务 | `DBServer/*` | `cmd/dbsrv`、`pkg/db` | 部分完成（角色快照含背包/装备/技能/仓库） |
| 玩家/角色 | `ObjActor.pas`(40k 行) | `pkg/game/actor/player.go`、`cmd/m2server` | 部分完成 |
| 怪物 | `ObjMon*.pas`、`AI3.pas` | `pkg/game/actor/monster*.go`、`mongen.go` | 部分完成 |
| 英雄 | `ObjHero.pas` | `pkg/game/actor/hero.go` | 部分完成 |
| NPC/脚本 | `ObjNpc.pas`(17k 行)、`ScriptEngn.pas` | `pkg/game/npc`、`pkg/script`（`RunScriptAt` 可执行 NPC 脚本） | 大部分完成 |
| 技能 | `Magic.pas`(4.6k 行) | `pkg/game/skill` | 部分完成 |
| 物品 | `ItmUnit.pas`(2k 行) | `pkg/game/item` | 部分完成 |
| 地面掉落物 | `ItemEvent.pas` | `pkg/game/item/item.go`（归属保护/过期清理） | 已完成 |
| 套装/物品组 | `GroupItems.pas`(279 行)、`ItemSet.pas`（配置编辑器） | `pkg/game/item/group.go` | 已完成 |
| 地图 | `MapPoint.pas`、`Envir.pas`(2.6k 行)、`LocalDB.pas`（MapInfo） | `pkg/game/map` | 部分完成 |
| 交易 | `ObjActor.pas`（交易/交易行） | `pkg/game/actor/trade.go` | 部分完成 |
| 仓库 | `StorageEngn.pas`(740 行) | `pkg/game/actor/storage.go` | 部分完成 |
| 寄售/集市 | `SellEngn.pas`(1.3k 行) | `pkg/game/market` | 已完成 |
| 玩家摆摊 | `ObjActor.pas`（`ClientStartStore`） | `pkg/game/actor/store.go` | 已完成 |
| 角色数据前端 | `FrnEngn.pas`(693 行，DB 读写队列) | `pkg/db` + `savePlayerData` | 部分完成 |
| 决斗 | `DuelEngn.pas`(860 行) | `pkg/game/duel` | 已完成 |
| 行会 | `Guild.pas`(1.3k 行) | `pkg/game/guild` | 部分完成 |
| 组队 | `ObjActor.pas`（队伍逻辑） | `pkg/game/actor/group.go` | 部分完成 |
| 状态效果 | `ObjActor.pas`（`m_wStatusTimeArr`） | `pkg/game/actor/status.go` | 已完成 |
| 排行榜 | `Ranking.pas` | `pkg/game/ranking` | 部分完成 |
| 邮件 | `M2Share.pas`（邮件） | `pkg/game/mail` | 部分完成 |
| 宠物 | `ObjMon*.pas`（宠物） | `pkg/game/pet` | 部分完成 |
| 任务 | `Quest`（脚本驱动） | `pkg/game/quest` | 部分完成 |
| 城堡/沙巴克 | `Castle.pas`(1.4k 行)、`CastleManage.pas` | `pkg/game/castle*.go`、`cmd/m2server/castle_handlers.go` | 大部分完成 |
| 事件 | `Event.pas`(700 行) | `pkg/game/event` | 部分完成 |
| 公告 | `NoticeM.pas` | `pkg/game/notice.go` | 部分完成 |
| GM 命令 | `GameCommand.pas`(1.1k 行) | `pkg/game/command.go` | 部分完成 |
| 环境/天气 | `Envir.pas` | - | 未开始 |
| 物品事件 | `ItemEvent.pas` | - | 未开始 |
| 机器人 | `ObjRobot.pas`、`ObjPlayRobot.pas` | `pkg/game/robot`（定时脚本机器人 + 个人机器人） | 已完成 |
| 特殊怪物 | `ObjAxeMon.pas`、`ObjGuard.pas`、`ObjMonMir3.pas` | `pkg/game/actor/monster*.go`（守卫索敌、飞斧、Mir3 特殊能力） | 已完成 |
| 插件系统 | `PlugIn.pas`、`PlugOfEngine.pas` | - | 未开始 |
| GM 视图工具 | `View*.pas` | - | 不需要（仅服务端管理 UI） |

## 2. 协议层细节

`HEROVERSION = 1` 时原始结构体长度（已按该布局修正）：

| 结构 | 长度 | 说明 |
| --- | --- | --- |
| `TStdItem` | 141 | `Name` 为 `string[30]`，含附加属性、`AddValue`、`AddPoint`、`MaxDate` |
| `TUserItem` | 74 | 含 `btValue`、`AddValue`、`AddPoint`、`btValue2` |
| `TClientItem` | 149 | `TStdItem` + `MakeIndex` + `Dura` + `DuraMax` |
| `TClientSellItem` | 172 | `sCharName` + `dSellDateTime` + `TClientItem` |
| `TUserStateInfo` | 1992 | 13 件装备 × `TClientItem` |

已实现的公共编解码（`pkg/protocol/encode6bit.go`）：

- `Encode6BitBuf` / `EncodeBuffer` / `EncodeString`
- `Decode6BitBuf` / `DecodeBuffer`
- `DateTimeToDouble` / `DoubleToDateTime` / `GetDayCount`
- `SetPascalString` / `PascalString`（Pascal 短字符串读写）

## 3. 寄售/集市系统（已完成）

移植自 `SellEngn.pas` 与 `ObjNpc.pas` 中的 `TMerchant.ClientSellOffItem`、
`TMerchant.ClientGetDetailSellGoodsList`、`TPlayObject.ClientGetSellGoodList`。

### 数据模型（`pkg/game/market/selloff.go`）

- `SellOffInfo`：角色名、上架时间、售价、`item.TUserItem`
- 索引：全量列表、按角色、按物品名、按类别（1 衣服 2 武器 3 首饰 4 护身符 5 其他）
- `sold` 列表：已售出待领取金币的记录
- 税金：`market.taxrate`（默认 10%），上限：`market.maxcount`（默认 10 件）
- 持久化：`Market_SellOff/UserSellOff.json`
- 过期：`AddValue[0] == 1` 且 `MaxDate` 已过的记录会被清理

### 协议

| 方向 | ID | 常量 | 说明 |
| --- | --- | --- | --- |
| C→S | 4004 | `CM_SENDSELLOFFITEM` | 上架，`Param`=NPC，`Tag/Series`=MakeIndex，`body`=`物品名/价格` |
| C→S | 4005 | `CM_SENDBUYSELLOFFITEM` | 购买，`Tag/Series`=MakeIndex，`body`=物品名 |
| C→S | 4006 | `CM_SENDQUERYSELLOFFITEM` | 查询某物品寄售详情，`Param`=NPC，`Series`=页码 |
| C→S | 20008 | `CM_SENDSELLOFFGOODSLIST` | 集市列表，`Param`=类型，`Tag`=页码，`body`=搜索名 |
| C→S | 20013 | `CM_SENDGETSELLITEMGOLD` | 取回已售金币 |
| S→C | 20005 | `SM_SENDUSERSELLOFFITEM` | 上架列表 |
| S→C | 20006 / 20007 | `SM_SENDUSERSELLOFFITEM_OK/FAIL` | 上架结果（`Param` 为错误码：-1 系统、-2 耐久、-3 数量、-4 禁止） |
| S→C | 20008 | `SM_SENDSELLOFFGOODSLIST` | 集市列表，`Param`=类型，`Tag`=页码，`Series`=总页数 |
| S→C | 20009 | `CM_SENDSELLOFFITEMLIST` | 物品详情列表，`Tag`=NPC，`Series`=条数 |
| S→C | 20010 / 20011 | `SM_SENDBUYSELLOFFITEM_OK/FAIL` | 购买结果（成功时 `Param/Tag` 为金币低/高位，失败 `Param` 为 1 已下架/2 背包满/3 金币不足） |

### 服务器接线

- `cmd/m2server/market_handlers.go`：`initMarketEngine`、`handleSellOffGoodsList`、
  `handleSellOffItem`、`handleBuySellOffItem`、`handleGetSellItemGold`
- `cmd/m2server/main.go`：启动时初始化、关闭时保存、消息分发

## 4. 决斗系统（已完成）

移植自 `DuelEngn.pas` 与 `ObjActor.pas` 中的 `ClientDuelTry`、`ClientAddDuelItem`、
`ClientDelDuelItem`、`ClientChangeDuelGold`、`ClientDuelEnd`、`DuelCancel`。

### 数据模型（`pkg/game/duel/duel.go`）

- `Info`：`Owner`/`Duel` 双方（角色名、押金、胜负）、赌注物品列表、是否结束、开始时间
- `Add` 建立决斗记录，`AddItem` 记录赌注物品，`Defeat` 标记胜负，`Settle` 由胜者领取
  全部押金与物品
- 持久化：`Duel_DuelOff/Duel.json`
- 玩家状态字段（`actor.Player`）：`DuelCreat`、`StartDuelCreat`、`DuelItemList`、
  `DuelGold`、`DuelOK`、`Dueling`、`StartDuel`、`DuelLastTick`

### 协议

| 方向 | ID | 常量 | 说明 |
| --- | --- | --- | --- |
| C→S | 4078 | `CM_DUELTRY` | `body` 为目标角色名 |
| C→S | 4079 | `CM_DUELADDITEM` | `Param`=MakeIndex，`body`=物品名（最多 5 件） |
| C→S | 4080 | `CM_DUELDELITEM` | 取回赌注物品 |
| C→S | 4081 | `CM_DUELCANCEL` | 取消决斗 |
| C→S | 4082 | `CM_DUELCHGGOLD` | `Param`=押金总额 |
| C→S | 4083 | `CM_DUELEND` | 确认决斗 |
| S→C | 4084 | `SM_DUELTRY_FAIL` | 请求失败 |
| S→C | 4085 | `SM_DUELMENU` | 打开决斗面板，`body` 为对方名字 |
| S→C | 4086 | `SM_DUELCANCEL` | 决斗取消 |
| S→C | 4087 / 4088 | `SM_DUELADDITEM_OK/FAIL` | 加入赌注结果 |
| S→C | 4089 / 4090 | `SM_DUELDELITEM_OK/FAIL` | 取回赌注结果 |
| S→C | 4091 / 4092 | `SM_DUELREMOTEADDITEM/REMOTEDELITEM` | 对方增删赌注，`body` 为 6Bit 编码的 `TClientItem` |
| S→C | 4093 / 4094 | `SM_DUELCHGGOLD_OK/FAIL` | `Recog`=押金，`Param/Tag`=金币低/高位 |
| S→C | 4095 | `SM_DUELREMOTECHGGOLD` | 对方修改押金 |
| S→C | 4096 | `SM_DUELSUCCESS` | 双方确认，决斗开始 |

### 服务器接线

- `cmd/m2server/duel_handlers.go`：`initDuelEngine`、`handleDuelTry`、`handleDuelAddItem`、
  `handleDuelDelItem`、`handleDuelChgGold`、`handleDuelEnd`、`handleDuelCancel`、
  `duelDefeat`
- `cmd/m2server/main.go`：启动/关闭初始化与保存，`killedPlayer` 中结算决斗

## 5. 玩家摆摊（已完成）

移植自 `ObjActor.pas` 的 `ClientStartStore`、`ClientCancelStore`、
`ClientQueryUserStoreState`、`ClientBuySroreItem`。

- 玩家状态（`pkg/game/actor/store.go`）：`StoreItems`、`Store`、`StoreMsg`，
  摊位物品仍保留在背包中，购买时才移除；关闭摊位不丢失物品
- 协议：
  - `CM_STARTSTORE (5115)`：`Param`=上架数量，`body` 为多个 `EncodeBuffer(TItemIndex)` 以 `/` 连接
  - `CM_STOPSTORE (5116)`、`CM_QUERYSTORE (5117)`、`CM_BUYSTOREITEM (5121)`
  - `SM_SENDSTARTSTORE_OK/FAIL (5124/5126)`、`SM_SENDSTOPSTORE_OK (5125)`
  - `SM_SENDSTORE (5114)`：`Recog`=玩家 ID，`Param`=摊位状态
  - `SM_USERSTOREITEMS (5120)`：`EncodeBuffer(TUserStoreStateInfo)`（2320 字节）
  - `SM_DELSTOREITEM (5118)`：`EncodeBuffer(TClientItem)`
  - `SM_SENDBUYSTOREITEM_OK/FAIL (5122/5123)`：失败 `Recog` 为 -1 金币不足、-2 物品不存在、-3 背包已满、-4 摊位未开启
- 只有 `MapInfo.txt` 中标记 `OPENSTORE` 的地图允许摆摊

## 6. 物品组（套装）与地图标记（已完成）

- `pkg/game/item/group.go`：移植 `GroupItems.pas`，从 `envir/GroupItems.txt` 读取
  各部位物品名、`FLD_RATE1..20` 百分比加成、`FLD_FLAG1..20` 特殊状态；
  `Match` 按穿戴部位匹配，`RateValue` 按百分比加成
- `actor.Player.ApplyGroupItems` 在 `RecalculateAbility` 中应用：
  HP/MP、AC/MAC/DC/MC/SC/CC、命中/速度、魔法躲避、毒/血/蓝恢复，以及
  麻痹、魔法盾、传送、复活、护身戒指、快速升级、探宝、隐身等特殊状态
- `pkg/game/map/mapinfo.go`：解析 `envir/MapInfo.txt`（`[地图名] 描述|主地图 服务器编号 标记...`），
  支持 `SAFE`、`FIGHT`、`FIGHT3`、`DARK`、`DAY`、`EXPRATE(n)`、`SNOW(n)`、`FOG(colour)`、
  `OPENSTORE`、`DUEL`、`FIGHTPK`、`HORSE`、`NORECALLHERO` 等标记
- 进入地图时发送 `SM_SENDSNOW (5113)` 与 `SM_SENDM3FOG (5219)`

## 7. 地面掉落物（已完成）

移植 `ItemEvent.pas` 的归属保护与过期逻辑（`pkg/game/item`）：

- `ItemDrop.CreateTime`、`ProtectFor`、`ExpiredAt`
- `CanBePickedBy(playerID, now)`：归属玩家在保护期内优先拾取，保护期（默认 2 分钟）后任何人可拾取
- 掉落物默认存活 1 小时，`AddValue[0] == 1` 的限时物品按 `MaxDate` 过期
- 游戏主循环每 300 tick 清理过期掉落物

## 8. 物品随机属性与文本数据表（已完成）

移植 `ItmUnit.pas` 的随机属性系统（`pkg/game/item/addvalue.go`）：

- `CalcAddValue` / `MakeStdItem`：把 `btValue[0..7]` 与 `AddValue[7..12]` 按 `StdMode`
  叠加到基础属性（武器 5/6、衣服 10/11、首饰 15/19/20/21/22/23/24/26/30/51-64），
  并处理神圣属性（`btValue[7]`）、需求等级/力量（`btValue[5]/[6]`）
- `RandomUpgrade`：按 `StdMode` 分派到武器/衣服/项链 19/项链 202124/手镯 26/戒指 22/23/头盔，
  概率与数值取自 `ItmUnit.pas` 默认值（`DefaultRandomUpgradeConfig` 可覆盖）
- 怪物掉落装备时自动生成随机属性（`TMonster.MakeDropUserItem`）
- 所有发送 `TStdItem` 的位置（背包、装备、交易、寄售、摊位、决斗）统一走
  `item.MakeStdItem(attr, userItem)`，客户端显示与属性计算一致

数据表加载（无文件时回退到内置表）：

- `envir/StdItem.txt`：CSV（`Name,StdMode,Shape,Weight,Looks,DuraMax,AC,MAC,DC,MC,SC,CC,Need,NeedLevel,Price,ItemType,AniCount,Desc`）
- `envir/Magic.txt`：CSV（`MagicID,Name,EffectType,Spell,Power,MaxPower,Job,DelayTime,Description`）
- 启动时 `loadStdItems` / `loadMagics` 自动加载并记录日志

## 9. 沙巴克攻城（部分完成）

移植 `Castle.pas` 的攻城状态机（`pkg/game/castle_war.go`）：

- 配置：`envir/CastleConfig.txt`（INI），字段 `Name/Map/PalaceMap/PalaceX/PalaceY/
  SecretMap/MainDoor/LeftWall/RightWall/HomeMap/HomeX/HomeY/WarHour/WarTime/
  GetCastleTime/ShowEndMsg/WarRangeX/WarRangeY/OwnerGuild`
- 攻城登记：`RegisterAttack`（拥有者、攻城进行中、重复登记会被拒绝）
- 状态机 `Process(now)`：每日重置税收；到 `WarHour` 且有登记时开战（广播开始消息）；
  临近结束广播提醒；超过 `WarDuration` 自动结束
- 占宫：`CanGetCastle`（开战满 `GetCastleTime` 且王宫地图内没有其他公会成员），
  `CaptureCastle` 转移归属并广播；服务端每 10 tick 检查王宫地图玩家公会
- 战区判定 `InWarArea`（城堡中心范围 + 王宫/密道地图）
- 税收：`AddTax`/`CollectTax`/`IncomeToday`
- 持久化：`envir/Castle_<id>.json`（归属、税金、攻城时间）
- 广播钩子：`game.CastleBroadcast`（服务端注入全服系统消息）
- GM 命令：`@REGCASTLE <城堡> <公会>`、`@STARTCASTLE`、`@STOPCASTLE`、`@CASTLEINFO`
- `actor.Player.SendMessage` 通过 `actor.SendMessageToPlayer` 钩子真正下发系统消息

尚未完成：城门/城墙/守军/弓箭手对象与耐久（`TDefenseUnit`）、占宫后刷新成员名称颜色、
攻城奖杯/沙巴克消息（`SS_211` 跨服消息）。

## 10. 角色数据持久化（已完成）

`cmd/m2server/player_persist.go` 把角色完整数据以 JSON 快照写入 `PlayerData` 字段：

- 基础：等级、经验、金币、HP/MP、地图坐标、方向、PK 值、发型
- 背包 `BagItems`、穿戴 `UseItems`（按装备类型落位）
- 技能 `MagicList`（MagIdx/Level/Key）
- 仓库 `Storage` 与仓库金币

流程：登录选角后 `loadPlayerSnapshot` 覆盖默认数据；断开连接/关闭服务器时
`savePlayerData` 更新角色行并写入快照。存储层沿用 `db.Database` 的
`SavePlayerData/LoadPlayerData`（MySQL/SQLite/Memory 均支持）。

## 11. 城堡防御与城堡总管 NPC（已完成）

`pkg/game/castle_defense.go`：

- `DefenseUnit`：城门/城墙/守卫/弓箭手对象（耐久、石像状态、摧毁状态、修复）
- `CastleDefense`：城门开关、城墙伤害（和平期免疫）、守卫 4 名、弓箭手 12 名
- `SetWarMode`：开战城墙可受伤、城门复位；结束/占宫后恢复和平
- 事件钩子 `OnDoorChanged` / `OnUnitChanged`，服务端广播
  `SM_OPENDOOR_OK (612)` / `SM_CLOSEDOOR (614)`
- 持久化 `envir/CastleDefense_<id>.json`

沙巴克总管 NPC（`cmd/m2server/castle_handlers.go`）：

- `CM_CLICKNPC` 点击 ID 100 打开对话
- `@攻城登记`（需行会会长）、`@收取税金`（需拥有者行会成员）、`@城门开关`、`@攻城状态`
- 玩家点击城门时 `CM_OPENDOOR` 校验权限并广播开门/锁门

## 12. 物品升级/炼金石（已完成）

`pkg/game/item/addvalue.go` 补充：

- `GetNewValue`（0 增加 / 1 减少 / 2 设置）
- `UpgradeItemValue`：对应 `UpgradeItems_`，按 `StdMode` 把 `TStdItem` 高低字写入
  `btValue`（最大值）与 `AddValue`（最小值）
- `UpgradeItemValueX`：对应 `UpgradeItemsX_`，按属性序号单独调整

## 13. NPC 脚本引擎（大部分完成）

`pkg/script/runner.go` 新增带上下文的脚本执行器：

- `Context`：玩家、NPC 名称/地图/坐标、变量表、输出（`SayText`、`Buttons`、`Closed`）
- `RunScript` / `RunScriptAt`：从头或指定标签执行；标签支持 `@name` 与 `[name]` 写法
- 流程控制：`IF`/`ELSE`/`ENDIF`、`GOTO`、`CALL`/`RETURN`、`CLOSE`、`BREAK`
- 对话：`SAY`（累积文本）、`BUTTON <label>`（对话选项）
- 物品/金币：`GIVE`、`TAKE`、`MAKE`、`DESTROY`、`REPAIR`、`UPGRADE`
- 玩家：`MAPMOVE`、`KICK`
- 变量：`SETVAR`、`CMPVAR`（`>` `<` `=` `>=` `<=` `<>`）
- 状态：`SETSTATUS`、`CLEARSTATUS`
- 个人机器人：`TIMEOPEN`、`TIMECLOSE`
- 队伍/宠物/文本：`RECALLGROUP`、`CLEARPET`、`FORMATMSG`
- 其他：`REVIVE`、`GIVEHORSE`/`TAKEHORSE`、`GIVEHERO`/`CLEARHERO`、`CLEARSKILL`、
  `OPENSHOP`、`SENDDEALMENU`、`SENDUPGRADEMSG`
- 条件：`CHECKLEVELEX`、`CHECKGOLD`、`CHECKITEM`、`CHECKGENDER`、`CHECKJOB`、
  `CHECKPKPOINT`、`CHECKINMAP`、`CHECKRANGE`、`CHECKDEAD`、`CHECKSKILL`、`CHECKONLINE`、
  `CHECKQUEST`、`CHECKRIDING`、`CHECKSTORE`、`CHECKHERO`、`CHECKGROUP`、
  `CHECKGUILDMEMBER`、`RANDOM`

服务端接线（`cmd/m2server/npc_script.go`）：

- 点击 NPC 时优先读取 `envir/Npc_<NPC名>.txt`（或 `NPC.ScriptFile`），存在则执行脚本并发送对话
- 玩家选择对话选项后从对应标签继续执行
- 脚本按路径缓存

示例脚本：

```
[@main]
#IF CHECKLEVELEX > 5
SAY 欢迎，强者
BUTTON @reward
#ELSE
SAY 回去练级吧
#ENDIF

[@reward]
GIVE 金创药(小) 1
SAY 这是你的奖励
```

## 14. 机器人（已完成）

`pkg/game/robot/robot.go` 移植 `ObjRobot.pas`：

- `Robot`：名称、脚本文件、独立角色数据（`actor.Player`）、解析后的脚本、定时任务列表
- 脚本格式（`envir/Robot_def/<名称>.txt`）：
  ```
  ROBOT_AUTORUN RUNNPC_LABEL RUNONMIN 5 @work
  ROBOT_AUTORUN RUNNPC_LABEL SEC 30 @tick
  ```
  支持 `RUNONWEEK <周:时:分>`、`RUNONDAY <时:分>`、`RUNONHOUR <分>`、`RUNONMIN <分>`、
  `RUNONSEC <秒>`，以及间隔方式 `DAY/HOUR/MIN/SEC <间隔>`
- `Manager`：`LoadDir` 批量加载、`Run(now)` 推进全部机器人、`Reload` 热加载
- 服务端：启动加载 `envir/Robot_def`，主循环每秒推进；GM 命令 `@RELOADROBOT`

## 15. 状态效果系统（已完成）

`pkg/game/actor/status.go` 移植 `ObjActor.pas` 的 `m_wStatusTimeArr` / `m_wStatusArrValue`：

- 状态编号与源码一致：`POISON_DECHEALTH 0`、`POISON_DAMAGEARMOR 1`、`POISON_FREEZE 2`、
  `POISON_LOCKSPELL 3`、`POISON_DONTMOVE 4`、`POISON_STONE 5`、`POISON_SLOWDOWN 6`、
  `STATE_RAGEDEMEGEUP 7`、`STATE_TRANSPARENT 8`、`STATE_DEFENCEUP 9`、
  `STATE_MAGDEFENCEUP 10`、`STATE_BUBBLEDEFENCEUP 11`、`STATE_PROTECTIONFIELDDEFENCEUP 12`、
  `POISON_BLIND 13`、`POISON_CHAOS 14`、`STATE_MAGICBOOSTERUP 15`
- API：`MakeStatus`/`ClearStatus`/`ClearAllStatus`/`HasStatus`/`StatusValue`/`StatusRemain`/`ProcessStatus`
- 效果：
  - 冰冻/石僵/禁动 → `CanMove` 返回 false（移动返回 `SM_MOVEFAIL`）
  - 冰冻/石僵/禁魔 → `CanCast` 返回 false（施法被拒绝）
  - 隐身 → 怪物 `SearchTarget` 跳过该玩家
  - 防御/魔防/魔法盾 → 伤害减免（上限 100%）
  -  Rage → 攻击力加成
- 主循环每秒 `ProcessStatus` 递减并清理过期状态
- 脚本命令：`SETSTATUS <状态> <强度> <秒>`、`CLEARSTATUS <状态>`

## 16. 个人机器人（已完成）

`pkg/game/robot/play_robot.go` 移植 `ObjPlayRobot.pas`：

- 配置 `envir/Robot.txt`：`<角色名> <脚本名> 1`
- `PlayRobot`：绑定角色名、脚本、定时任务，按玩家分别记录上次执行时间
- `PlayRobotManager`：`LoadFile`/`Reload`/`RunFor`
- 玩家字段 `RobotEnabled`（对应 `m_boRunPlayRobotManage`），由脚本 `TIMEOPEN`/`TIMECLOSE` 开关
- 服务端：启动加载 `envir/Robot.txt`，主循环每秒为开启机器人的在线玩家推进；
  GM 命令 `@RELOADPLAYROBOT`

## 17. Mir3 特殊怪物能力（已完成）

`pkg/game/actor/monster_ability.go` 移植 `ObjMonMir3.pas` 的怪物 AI：

- 能力类型：`AbilityHealer`（食蚁兽治疗光环）、`AbilityElectric`（电鳗闪电 + 禁魔）、
  `AbilityAroundAttack`（玛拉芬范围攻击）、`AbilityThunderBolt`（努马僧侣雷击）、
  `AbilityMassAttack`（红魔僧群攻）、`AbilityPoisonAttack`（沙鲨降防毒）、
  `AbilityThorns`（诅咒仙人掌反伤）、`AbilityEarthQuake`（恶魔皇帝地震眩晕）
- `SpecialAbilityConfig`：触发间隔、范围、概率、强度、毒素类型/时长
- `ApplyMir3Ability` 按怪物名称自动赋予能力（英文名与常见中文名）
- 特殊能力在 `AI_Attack` 中按冷却与概率触发，治疗者在 `AI_Idle` 中治疗附近同类
- 反伤在 `StruckBy` 中结算；范围技能广播 `RM_MAGICFIRE`，雷击广播 `RM_LIGHTING`
- `DesertHermit` 自动设为远程（复用飞斧/远程逻辑）

## 18. 城堡守军入场与外部脚本调用（已完成）

- `pkg/game/castle_guard.go`：`SpawnCastleDefenders` 把 4 名守卫 + 12 名弓箭手作为怪物放入王宫地图，
  记录生成的怪物 ID；`DespawnCastleDefenders` 按 ID 精确移除
- 启动时生成守军，攻城开始（`SetWarMode(true)`）时补充生成
- 脚本 `CALL <文件名> <标签>` / `PERFORM <文件名> <标签>` 支持跨文件调用，
  通过 `script.ExternalScriptLoader` 注入（服务端从 `envir/` 读取并复用 NPC 脚本缓存），
  带 16 层递归保护

## 19. 银行与脚本细节（已完成）

- 银行（源码 `BnkEngn.pas` 仅有空框架，无脚本命令）按 `StorageEngn` 仓库金币实现：
  - 脚本命令 `SAVEGOLD <数量>`、`GETGOLD <数量>`、`VIEWGOLD`
  - 条件 `CHECKBANK` / `CHECKBANKGOLD` / `CHECKSTORAGEGOLD`（与 `CHECKGOLD` 用法一致）
  - 示例脚本 `envir/Npc_银行管理员.txt`
- `#ACT` / `#ELSEACT` 动作块标记正确解析（不影响执行）
- `SENDMSG <类型> <文本>` 与 `ObjNpc.pas` 的 `ActionOfLineMsg` 一致：
  - `0` 全服广播、`1` 广播加 `(*)`、`2` 广播加 `[NPC名]`、`3` 广播加 `[玩家名]`
  - `5/6/7` 发送系统消息、`8` 行会消息、`4`/缺省为 NPC 对话
  - 支持 `%s`(玩家名)、`%x`/`%y`(坐标)、`%m`(地图)、`%d`(NPC 名) 占位符
- `CHANGEMODE <1|2|3> <0|1>`：管理员/超人/观察者模式开关（玩家新增
  `AdminMode`/`SuperMan`/`Observer` 字段并给出提示消息）

## 20. 协议修正：TDefaultMessage 改为 12 字节（P3 关键修复）

`Common/Grobal2.pas` 中 `TDefaultMessage` 为 12 字节（`Recog` 4 + `Ident`/`Param`/`Tag`/`Series` 各 2），
而 Go 实现此前使用了 14 字节（末尾 2 字节填充），导致所有消息体偏移错位 2 字节。
已修正：

- `protocol.TDefaultMessage.Pack/UnpackDefaultMessage` 改为 `SizeDefaultMessage = 12`
- `cmd/m2server` 全部消息构造/解析偏移改用 `protocol.SizeDefaultMessage`
- `cmd/loginsrv` 客户端消息体偏移由 `raw[12:]` 改为 `raw[SizeDefaultMessage:]`
- `cmd/rungate`、测试客户端、`pkg/network` 同步修正
- **统一 6bit 编解码**：`cmd/logingate`、`cmd/loginsrv`、`cmd/rungate` 以及全部测试工具
  （`auto_test`、`client_test`、`full_login_test`、`game_test`、`mir2_test`、`rg_test`、
  `test_client`、`test_decode`、`test_encode`、`test_login_srv`、`test_server`、`test_server2`）
  的 `encode6Bit/decode6Bit/encodeString/decodeString` 全部改为调用
  `protocol.EncodeBuffer/DecodeBuffer`。其中 `logingate` 与 `loginsrv` 的旧实现存在
  `(buffer>>bits)&0x3F+0x3C` 运算符优先级错误，会生成错误字节，现已消除
- 新增协议与包布局测试（12 字节头、6bit 往返、消息体偏移）

## 21. 跨服消息说明（源码已禁用）

`UserEngine.SendServerGroupMsg(SS_204/SS_211/SS_212, ...)` 在 `Castle.pas`、`ObjActor.pas`
中全部被注释，说明本源码版本的跨服广播实际未启用。因此仅需支持登录服会话消息：

- `SS_OPENSESSION (100)`：绑定账号与会话，写入 `SessionMap`
- `SS_CLOSESESSION (101)`：解绑会话

`cmd/m2server/serverlink_test.go` 覆盖：正常开/关会话、非法包头、过短包。

## 22. 物品/魔法数据改为数据库优先加载（P0 已解决）

原始服务端 `LocalDB.pas` 的 `LoadStdItemDB` / `LoadMagicDB` 使用 SQL 查询：

- `SELECT * FROM StdItems ORDER BY Idx`（列：Idx/Name/StdMode/Shape/Weight/AniCount/Source/
  Reserved/Looks/DuraMax/Ac/Ac2/Mac/Mac2/Dc/Dc2/Mc/Mc2/Sc/Sc2/Cc/Cc2/Need/NeedLevel/Price/Descr）
- `SELECT * FROM Magic`（列：MagId/MagName/EffectType/Effect/Spell/Power/MaxPower/Job/
  NeedL1..3/L1Train..L3Train/Delay/DefSpell/DefPower/DefMaxPower/Descr）

**因此 SQLite 完全可行**（原始数据本身就是 SQL 表，不是私有二进制格式）。已实现：

- `pkg/db.Database` 新增 `QueryMap(sql, args...) ([]map[string]any, error)`，
  MySQL/SQLite 共用 `queryMap` 实现，Memory 返回明确错误以便回退
- `cmd/m2server/std_data.go`：`loadStdItemsFromDB` / `loadMagicsFromDB` 按上述表结构读取，
  `Ac/Ac2` 等成对列按低/高 16 位打包；行→结构体的转换拆成 `stdItemsFromRows` /
  `magicsFromRows` 便于测试
- 启动顺序调整为：初始化数据库 → 尝试从数据库加载物品/魔法 → 失败再读
  `envir/StdItem.txt`、`envir/Magic.txt` → 最后回退内置表
- 若使用 SQLite 但构建时 `CGO_ENABLED=0`，会给出明确错误提示
  （`sqlite driver requires CGO_ENABLED=1 ...`），可改用 mysql/memory 或开启 cgo 重新构建

## 23. 魔法特效按 MagicID 扩展（已完成）

`pkg/game/skill/magic_by_id.go` 按 `Magic.pas` 的 `case wMagicId` 结构补充技能特效：

| MagicID | 技能 | 效果 |
| --- | --- | --- |
| 14/50/56 | 幽灵盾/护身盾/防护领域 | `StatusBubbleDefenceUp` 魔法盾（30+10×等级，120 秒） |
| 16 | 神圣战甲术 | `StatusMagDefenceUp` 魔防提升 |
| 18/19/249/259 | 隐身术/高级隐身/潜行/黑暗之身 | `StatusTransparent` 隐身 |
| 8/37 | 抗拒火环/能量排斥 | 推开周围 2 格目标并造成半额伤害 |
| 27/55 | 野蛮冲撞/冲撞 | 移动到目标身边并造成伤害 |
| 43 | 狮子吼 | 3 格内玩家石僵 2 秒、怪物受半额伤害 |
| 29 | 群体治疗 | 3 格内玩家回复生命 |
| 17/30/41 | 召唤骷髅/召唤神兽/召唤月灵 | 生成对应召唤物并归属施法者 |
| 57/58/36 | 战意/魔法强化/终极强化 | 攻击、魔法、双防状态增益 |
| 28 | 展现弱点 | 标记目标 |
| 200/209/210/211/45/51 | 火系范围魔法 | 3 格范围伤害 |

- `ApplyEffect` 先尝试 `ApplyMagicByID`，未命中再走原有按元素类型的分派
- 新增 `LoadExtendedMagics()`：内置魔法表补充上述技能（数据表加载后仍会补齐）
- 工具函数 `mapOf` / `distance`（切比雪夫距离）/ `pushAway`

## 24. 近战技能（战/法/道物理技能）实现（已完成）

`cmd/m2server/melee_skill.go`：

| 客户端指令 | 技能 | 耗蓝 | 伤害倍率 | 范围 |
| --- | --- | --- | --- | --- |
| `CM_HEAVYHIT` | 重击 | 0 | 1.5× | 正面 1 格 |
| `CM_BIGHIT` | 坚强击 | 0 | 1.2× | 正面 1 格 |
| `CM_POWERHIT` | 攻杀剑术 | 0 | 1.5× | 正面 1 格 |
| `CM_LONGHIT` | 刺杀剑术 | 25 | 1.6× | 直线 2 格 |
| `CM_WIDEHIT` | 半月弯刀 | 30 | 1.3× | 周围 8 格 |
| `CM_FIREHIT` | 烈火剑法 | 45 | 2.0× | 正面 1 格 |
| `CM_TWINHIT` | 双龙斩 | 46 | 1.8× | 正面 1 格 |
| `CM_CRSHIT` | 交叉斩 | 30 | 1.4× | 周围 8 格 |

- 需要技能时校验 `MagicList`，魔法不足则拒绝（不消耗、不结算）
- 伤害 =（`AddAbility.DC/2 + 等级/5 + 1`）× 倍率 ×（1 + Rage 加成），目标物理减免后结算
- 直线攻击命中目标后继续判定其后方格；范围攻击命中周围所有玩家/怪物
- `findActorAnywhere` 先查管理器再回退地图对象，避免对象未注册时结算失败
- `getMap` 在全局 `MapMgr` 为空时回退 `gamemap.GetMapManager()`

## 25. 召唤物管理与延迟范围伤害（已完成）

- `pkg/game/actor/summon.go`：
  - `TMonster` 新增 `IsSummon` / `SummonOwnerID` / `SummonExpire`
  - `MakeSummon(owner, duration)` 绑定主人与到期时间（默认 5 分钟）
  - `SummonExpired` / `ProcessSummons`（主循环清理到期召唤物）
  - `DismissSummons(ownerID)`（玩家下线时清除其召唤物）
- 技能召唤统一改用 `MakeSummon`（骷髅 10 分钟，神兽/月灵 5 分钟）
- `pkg/game/skill/pending.go`：延迟范围伤害
  - `ScheduleArea(now, caster, x, y, radius, power, delay, broadcastID)`
  - `ProcessPending(now)` 结算到期区域，对范围内怪物/玩家造成伤害并广播 `RM_MAGICFIRE`
  - 流星火雨延迟 600ms、火域延迟 400ms，范围 2 格
- 主循环每 tick 调用 `skill.GetMagicSystem().ProcessPending(time.Now())`

## 26. 召唤物跟随与剩余技能（已完成）

- `TMonster.followMaster`：召唤物距离主人超过 2 格时追踪，超过 12 格直接传送到主人身边；
  主人死亡后不再跟随
- 补充技能特效（`pkg/game/skill/magic_by_id.go`）：
  - 冰锥/红 strike/开天斩/马贝/风破：单体伤害 + 减速（`StatusSlowdown`）
  - 吸血术：按比例回复自身生命
  - 镜像：`StatusProtectionField` 反伤状态
  - 诅咒/大诅咒：混乱 + 失明 + 半额伤害
  - 净化：清除全部状态
  - 复活术：复活并恢复一半生命、清除状态
  - 空间锁定：范围内玩家禁动 3 秒
  - 召唤召回：把施法者召唤物拉回身边

## 27. `#SAY` 区块与 `SENDMSG` 颜色（已完成）

- `#SAY` 区块：`#SAY` 之后连续的纯文本行会合并成一段对话（遇到 `#`/`@`/`[`/空行或
  命令关键字时结束），支持多行 NPC 对话
- `SENDMSG` 颜色：类型 `5/6/7` 分别映射为红/绿/蓝前景色，服务端通过
  `sendSystemMessageColor` 写入 `SM_SYSMESSAGE` 的 `Param`（前景）与 `Tag`（背景）
- `Context.SystemColors` 与 `SystemText` 平行存储，`sendScriptResult` 按索引取色
- 新增 `isScriptCommand` 命令关键字表，避免 `#SAY` 区块吞掉后续 `BUTTON`/`GIVE` 等命令

## 28. `#ACT`/`#ELSEACT` 多分支语义（已完成）

- `#IF` 条件为假时跳过 `#ACT` 块并执行 `#ELSEACT` 块（`skipBlock` 同时识别 `ELSE`/`ELSEACT`）
- 条件为真顺序执行到 `#ELSEACT` 时跳过 else 分支
- 支持无 `#ELSEACT` 的 `#IF ... #ACT ... #ENDIF`，以及嵌套分支

## 29. 压测与性能基准（已完成）

新增基准测试（`go test -run XXX -bench .`）：

- `pkg/protocol`：消息 Pack/Unpack（0 allocs）、6bit 编解码、`TUserItem`/`TClientItem` Pack
- `pkg/network`：`EncodePacket`/`DecodeMessages`
- `pkg/game/actor`：怪物 `Think`、状态推进、能力重算、距离计算、索敌（20 名玩家）
- `pkg/script`：脚本执行与解析

并发压力测试（`pkg/network/gate_stress_test.go`）：

- 200 个并发客户端各发送 5 条消息，服务端全部收到（1000/1000）
- `MaxSessions` 上限：超出后新连接被服务端关闭

实测（i5-12600KF）：

```
BenchmarkDefaultMessagePack-16        0 B/op    0 allocs/op
BenchmarkDefaultMessageUnpack-16      0 B/op    0 allocs/op
BenchmarkEncode6BitBuf-16            48 B/op    1 allocs/op
BenchmarkTUserItemPack-16            80 B/op    1 allocs/op
BenchmarkRunScript-16               216 B/op    4 allocs/op
BenchmarkMonsterThink-16              7 B/op    0 allocs/op
BenchmarkPlayerStatusTick-16          6 B/op    0 allocs/op
BenchmarkMonsterSearchTarget-16     320 B/op    1 allocs/op
```

## 30. MonGen.txt 解析兼容（已完成）

按 `LocalDB.pas` 的 `LoadMonGen` 修正怪物刷新点解析：

- 支持带空格的怪物名（`"爆炸杖 盗贼"`），新增 `splitQuotedFields` 保留引号内空格
- 支持 `loadgen <文件名>` 指令，从 `envir/MonGen/<文件名>` 引入分文件（含 4 层递归保护）
- 字段顺序与源码一致：`<地图> <X> <Y> "<名称>" <范围> <数量> <刷新分钟> [集中率] [变色]`
- 新增示例 `envir/MonGen.txt`（6 个刷新点）

## 31. 热重载 GM 命令（已完成）

| 命令 | 权限 | 作用 |
| --- | --- | --- |
| `@RELOADNPC` | 8+ | 清空 NPC 脚本缓存，下次点击重新读取 `envir/Npc_*.txt` |
| `@RELOADMONGEN` | 8+ | 重新加载 `envir/MonGen.txt` 怪物刷新点 |
| `@RELOADITEM` | 8+ | 重新加载物品/魔法表（数据库优先，其次 `envir/*.txt`） |

- `reloadNPCScripts()` 返回清空前的缓存条数
- 回复通过 `actor.SendMessageToPlayer` 钩子下发
- 测试覆盖：缓存清空与重新加载、命令注册与权限、物品表重载回复

## 32. 脚本 `CALL` 返回位置修复（已完成）

修复 `CALL`/`PERFORM` 外部脚本后执行位置被覆盖的问题：

- 调用前保存 `CurScript`/`CurLine`，返回后恢复
- 调用返回后显式推进到下一行（此前会重复执行同一 `CALL`，造成死循环）
- 支持在 `#IF`/`#ACT` 分支内调用外部脚本，并在返回后继续执行后续行

测试：`call_flow_test.go`（多次调用顺序、分支内调用）。

## 33. 英雄背包/装备与行会同盟（已完成）

### 英雄背包与装备

| 方向 | 消息 | 说明 |
| --- | --- | --- |
| C→S | `CM_QUERYHEROBAGITEMS (5216)` | 查询英雄背包 |
| C→S | `CM_HEROTAKEONITEM (5139)` | 英雄穿戴背包物品 |
| C→S | `CM_HEROTAKEOFFITEM (5140)` | 英雄脱下装备 |
| C→S | `CM_HEROEAT (5145)` | 英雄服药 |
| C→S | `CM_HERODROPITEM (5147)` | 英雄丢弃物品 |
| C→S | `CM_MASTERBAGTOHEROBAG (5137)` | 主人背包 → 英雄背包 |
| C→S | `CM_HEROBAGTOMASTERBAG (5138)` | 英雄背包 → 主人背包 |
| C→S | `CM_HEROTAKEONITEMFROMMASTER (5141)` | 英雄直接穿戴主人背包物品 |
| C→S | `CM_HEROTAKEOFFITEMTOMASTER (5142)` | 英雄装备脱到主人背包 |
| S→C | `SM_HEROBAGITEMS (5169)` | 英雄背包列表 |
| S→C | `SM_HEROTAKEON_OK/FAIL (5174/5175)`、`SM_HEROTAKEOFF_OK/FAIL (5176/5177)` |
| S→C | `SM_HEROEAT_OK/FAIL (5178/5179)`、`SM_HERODROPITEM_SUCCESS/FAIL (5186/5187)` |
| S→C | `SM_MASTERBAGTOHEROBAG_OK/FAIL (5150/5151)`、`SM_HEROBAGTOMASTERBAG_OK/FAIL (5152/5153)` |
| S→C | `SM_HEROTAKEONITEMFROMMASTER_OK/FAIL (5154/5155)`、`SM_HEROTAKEOFFITEMTOMASTER_OK/FAIL (5156/5157)` |

- `pkg/game/actor/hero_bag.go`：`HeroAddItem`/`HeroDelItem`/`HeroFindItem`/`HeroTakeOn`/
  `HeroTakeOff`/`HeroEat`/`HeroDropItem`，`Hero.UseItems` 装备位
- `cmd/m2server/hero_bag_handlers.go`：消息处理与背包/属性同步

### 行会同盟

- `CM_GUILDALLY (1044)` / `CM_GUILDBREAKALLY (1045)` → `SM_GUILDMAKEALLY_OK/FAIL (768/769)`、
  `SM_GUILDBREAKALLY_OK/FAIL (770/771)`
- 仅行会会长可操作；`AddAlly`/`DelAlly` 修正为双向维护

## 34. 剩余客户端消息补齐（已完成）

| 消息 | 处理 |
| --- | --- |
| `CM_MERCHANTQUERYSELLPRICE (1012)` | 返回 NPC 回收价（售价一半，最低 1） |
| `CM_USERGETDETAILITEM (1015)` | 商品详情列表（6bit 编码 `TClientItem`） |
| `CM_USERMAKEDRUGITEM (1034)` | 合成（材料消耗 + 成品入包） |
| `CM_WANTMINIMAP (1033)` | 小地图请求（无小地图时返回 FAIL） |
| `CM_QUERYUSERLEVELSORT (3500)` | 等级排行（`SM_QUERYUSERLEVELSORT = 2500`） |
| `CM_HORSERUN (3009)` | 骑马移动并广播 `SM_HORSERUN` |
| `CM_SPEEDHACKUSER` | 提示并记录可疑客户端 |
| `CM_GUILDHOME (1036)` | 复用行会信息面板 |

- 合成配方：强效金创药（2×金创药(小)）、强效魔法药（2×魔法药(小)）、
  疗伤药（金创药(大)+魔法药(大)）
- `broadcastMessage` 在 `server` 未初始化时回退到 `broadcastToMap`，便于测试与单测

## 35. 宝箱系统（已完成）

按 `ObjActor.pas` 的 `ClientOpenBox` / `ClientGetBoxIndex` / `ClientGetBoxItem` 实现：

| 方向 | 消息 | 说明 |
| --- | --- | --- |
| C→S | `CM_OPENITEMBOX (5062)` | 打开背包中的宝箱（`Param`=MakeIndex，`body`=物品名） |
| C→S | `CM_GETSELBOXITEMNUM (5065)` | 请求随机可领取格子 |
| C→S | `CM_GETSELBOXITEM (5067)` | 领取指定格子 |
| C→S | `CM_GETBACKITEMBOX (5098)` | 关闭并取回剩余物品 |
| S→C | `SM_OPENITEMBOX_OK/FAIL (5063/5064)` | 宝箱格子列表（`idx/6bit(TClientItem)/`） |
| S→C | `SM_GETSELBOXITEMNUM (5066)` | 可领取格子下标（无剩余时 `10`） |
| S→C | `SM_GETBACKITEMBOX_OK/FAIL (5099/5100)` | 取回结果 |

- `pkg/game/item/box.go`：`IsBoxItem`（`StdMode=40` 且 `Shape>=12`）、`BoxTypeOf`、
  `RollBoxItems`（9 格随机）、`DefaultBoxPools`（木/银/金宝箱物品池）
- `pkg/game/actor/box.go`：`OpenBox`/`CloseBox`/`BoxAvailableIndex`/`TakeBoxItem`/`BoxRemaining`
- `pkg/protocol.TClientBoxItem`（143 字节：`boGive`+`boCenter`+`TStdItem`）

## 36. 屠宰系统（已完成）

按 `ObjActor.pas` 的 `ClientGetButchItem` 实现（`CM_BUTCH 1007`）：

- `TMonster` 新增 `BodyLeathery`（默认 50）、`MeatQuality`（默认 500）、`Skeleton`、`ButchCount`
- 每次屠宰：皮革 −(5..20)、肉质 −(100..300)，掉落 `兽皮` 与 `生肉`（肉质耗尽后不再掉肉）
- 皮革耗尽后尸体变为骷髅（`Skeleton`），广播 `RM_SKELETON` 并从地图/管理器移除
- 校验：目标必须已死亡、未风干、距离 ≤ 2 格
- 新增 `pkg/game/item/butcher.go`：`EnsureButcherItems()` 注册「兽皮」「生肉」物品
- 广播 `RM_BUTCH (10119)`，回复 `SM_BUTCH (637)`

## 37. 连续施法与英雄协同（已完成）

| 消息 | 实现 |
| --- | --- |
| `CM_STARTSERIESPELL (5211)` | 记录上次施放魔法并开始连续施法（`SM_STARTSERIESPELL_OK/FAIL 5213/5214`） |
| `CM_STOPSERIESPELL (5212)` | 停止连续施法 |
| `CM_SENDFINDITEMINFO (5110)` | 按名称返回物品信息（`SM_SENDFINDITEMINFO_OK/FAIL 5111/5112`） |
| `CM_HEROGROUPATTACK (5148)` | 让英雄锁定主人指定的目标 |
| `CM_HEROMAGICKEYCHANGE (5149)` | 调整英雄技能快捷栏 |
| `CM_SENDSEARCHSELLITEM (20012)` | 复用集市搜索分支 |

- `processSeriesSpell()` 每秒推进：对英雄目标位置连续施放 `LastMagicID`，MP 不足自动停止
- `getPlayerByID` / `allPlayers` 在全局 `PlayerMgr` 未初始化时回退 `actor.GetPlayerManager()`

## 38. 玩家商店消息（已完成）

源码中 `CM_OPENSHOP (9000)` / `CM_BUYSHOPITEM (9002)` 仅在 `UsrEngn.pas` 中做消息转发，
没有对应的服务端逻辑。这里在现有摊位数据（`TStoreItem`）之上补齐：

- `CM_OPENSHOP`：查看指定玩家摊位的商品列表（复用 `SM_USERSTOREITEMS`）
- `CM_BUYSHOPITEM`：购买摊位商品（`body` = `物品名/MakeIndex`）
  - 校验摊位开启、名称与序号、背包空间、金币
  - 金币转移、物品转移、双方背包/金币同步
  - 回复 `SM_BUYSHOPITEM_SUCCESS (9003)` / `SM_BUYSHOPITEM_FAIL (9004)`

## 39. 客户端消息缺口最终核对（已完成）

对 `pkg/protocol/message_id.go` 中全部 159 个 `CM_*` 做逐一核对：

- **133 个**已在 `cmd/m2server` 分发（含自定义 `*HIT` 技能消息）
- **19 个**属于登录/网关职责，由 `cmd/loginsrv`/`cmd/logingate` 处理：
  `CM_IDPASSWORD`、`CM_SELECTSERVER`、`CM_QUERYSERVERNAME`、`CM_ADDNEWUSER`、`CM_UPDATEUSER`、
  `CM_QUERYDELCHR`、`CM_RESTORECHR`、`CM_PASSWORD`、`CM_CHGPASSWORD`、`CM_SETPASSWORD`、
  `CM_GETBACKPASSWORD`、`CM_GETREGINFO`、`CM_QUERYUSERSET`、`CM_PROTOCOL`、
  `CM_LOGINNOTICEOK`、`CM_QUERYRANDOMCODE`、`CM_SENDRANDOMCODE`、`CM_RANDOMCODE`
- **7 个**源码中无对应服务端逻辑：`CM_THROW`、`CM_OPENSHOP`/`CM_BUYSHOPITEM`（已按摊位实现）、
  `CM_1005`、`CM_1017`、`CM_1042`、`CM_CLICKEVENTICON`、`CM_SENDSELLOFFITEMLIST`（仅服务端→客户端）

新增处理：`CM_REPAIRFIRDRAGON`（英雄火龙鳞修理）、自定义 `*HIT` 系列技能消息。

## 40. 健壮性与全局表保护（已完成）

针对畸形/随机报文做了加固与回归测试（`cmd/m2server/robustness_test.go`）：

- `ensureSession`：统一创建/获取 `SessionData`，替代 `handleMessage` 内的重复逻辑
- 全局表 nil 保护：`SessionMap`（`handleMessage`、`SS_OPENSESSION`）、`Sessions`（`onConnect`、`ensureSession`）
- 报文解析：`onMessage` 对短包、`RUNGATECODE` 头、随机字节均不 panic
- 协议解码：`DecodeBuffer`/`UnpackDefaultMessage`/`UnpackTUserItem` 对空包与截断包返回 nil/错误
- 编码回归：`EncodePacket` → `decodeDefault` 长度与字段一致

## 41. 物品使用系统（已完成）

按 `ObjActor.pas` 的 `TPlayObject.ClientUseItems` / `EatItems` / `EatUseItems` / `ReadBook`
完整实现 `CM_EAT`：

| StdMode | 行为 |
| --- | --- |
| 0/1/3 | 药水：Shape 1 直接恢复 HP/MP；Shape 2 解锁耐久；其余累加 `IncHealth/IncSpell`（每秒恢复）；StdMode 1 为食物（饥饿值）；StdMode 3 Shape 12 为时效增益药 |
| 3 Shape 1..11 | 回城卷（回城）、随机传送石（同图随机）、地牢逃脱卷（红名回红名村）、祝福油、行会回城卷、修复油、超级修复油 |
| 2 Shape 1/2/3 | 修复神水（修理全部装备）、随机传送石、按次数使用的物品（`@StdModeFunc`） |
| 4 | 技能书：按名称查找魔法，校验职业/等级/是否已学，发送 `SM_ADDMAGIC` |
| 7 | 按次数消耗（每次 −1000 耐久） |
| 31 | 解包：Shape 13..16 开箱（`SM_SHOWITEMBOX`），其余按 `envir/UnbindList.txt` 发放捆绑物品 |
| 49 | 聚灵珠（金币提取经验） |

- 新增 `spaceMovePlayer`：真实换地图（`RM_CHANGEMAP` + `RM_SPACEMOVE_SHOW`），
  脚本 `MAPMOVE` 通过 `actor.OnMapMove` 接入同一逻辑
- 新增 `processPlayerRecover`：`IncHealth/IncSpell` 每秒恢复
- 新增 `pkg/game/actor`：`MakeWeaponUnlock`、`WeightChanged`、`EquipPosition`
- 配置新增 `m2server.homemap/homex/homey/redhomemap/redhomex/redhomey/useitemspeed/bundlesize`
- 死亡散落背包：`actor.DieScatterBagRate`（`m2server.diescatterbagrate`，默认 3 即 1/3 概率），
  散落时广播地面物品并触发击杀者的 `@ScatterBagItems`

## 42. QFunction 触发脚本（已完成）

按源码 `g_FunctionNPC`（`envir/<market.def>/QFunction-0.txt`）实现触发脚本：

- 启动时加载 `envir/Market/QFunction-0.txt`，`@RELOADNPC` 一并刷新缓存
- 未定义的标签自动忽略（不会从第 0 行执行）
- 触发点：`@StdModeFunc<N>`、`@TakeOn<N>`/`@TakeOff<N>`、`@PlayDie`、`@PlayLevelUp`、
  `@KillPlay`、`@KillMon`、`@OnKillMob(<怪物名>)`、`@OpenBox`、`@ButchItem`、
  `@DropUseItems`、`@Magic`、`@SayMsgFilter`、`@OnHorse`、`@Defeat`/`@Victory`、
  `@GroupCreate`/`@GroupAddMember`/`@GroupDelMember`、`@PlayOffLine`/`@PlayReconnection`、
  `@MasterOK`
- 新增 `actor` 注入点：`OnPlayerLevelUp`、`OnPlayerDie`、`OnMonsterKilled`、
  `OnHeroCreated`、`OnHorseChanged`、`OnMapMove`
- 新增 `envir/Market/QFunction-0.txt` 示例与标签说明

## 43. 婚姻系统（已完成）

源码中婚姻流程硬编码在 `ObjNpc.pas`（需要面对面 `GetPoseCreate` 交互），这里以脚本命令形式提供：

- `Player` 新增 `SpouseName`/`MarryCount`/`Divorced`，并纳入角色快照持久化
- `Player.Marry(partner)`：校验未婚、异性、同地图后互为配偶
- `Player.Divorce()`：清空双方配偶并置 `Divorced`
- 脚本命令 `MARRY <角色名>` / `DIVORCE`（`envir/Npc_*.txt` 可调用）

## 45. 真实数据接入（已完成）

从 `mirserver\Mir200`（LOMCN 引擎）接入真实数据：

- 地图：`Map\*.map` 共 746 个文件；解析格式为 52 字节 `TMapHeader` + 12 字节/格 `TMapUnitInfo`
- 物品：`Envir\Database.mdb` 的 `StdItems` 表 → `envir/StdItem.txt`（908 条）
- 技能：`Magic` 表 → `envir/Magic.txt`（110 条）
- 怪物：`Monster` 表 → `envir/Monster.txt`（336 种）
- 刷新点：`Envir\MonGen.txt`（4495 个）
- 地图标记：`Envir\MapInfo.txt`（423 张）
- 怪物掉落：`Envir\MonItems\*.txt`（272 个文件、7367 条，`数量/概率 物品名 [数量]` 格式，gold 单独处理）
- 其他：`ItemBox/UnbindList/GroupItems/Robot/StartPoint/GuardList/MonSayMsg/MapQuest/MapMagicEvent/Merchant/Npcs/MiniMap`
- NPC：`Npcs.txt` + `Merchant.txt` 共 189 个，脚本来自 `Npc_def`（18 个）与 `Market_def`（280 个）；
  NPC 通过 `SM_TURN` + `TCharDesc` 广播出现，点击后执行对应脚本
- 出生点：`StartPoint.txt`（7 张地图），新建/临时角色随机取点
- 守卫：`GuardList.txt`（51 个），使用 `Guard` 怪物模板并以守卫 AI 运行
- 地图任务：`MapQuest.txt`（10 条）+ `MapQuest_def`（10 个脚本），击杀怪物后按 `[标记]=条件` 触发
- 沙巴克：`Castle/0/SabukW.txt` 覆盖城堡地图（3）、王宫、城门、3 段城墙、4 守卫、12 弓箭手
- 小地图：`MiniMap.txt` 已加载（服务端仅记录，小地图显示由客户端使用）
- `AdminList.txt`（GM 账号）、`DenyChrNameList.txt`（保留角色名）、`SafePoint.txt`、`AllowSellOffItem.txt`（878 个寄售白名单）
- `Command.ini` 命令别名（`LetShout` → `AllowShout` 等 7 条，注册为同处理器的别名命令）
- `MonSayMsg.txt` 怪物喊话（19 条）：受击、死亡、击杀玩家、刷新四种状态，`%s`/`%d` 变量替换
- `Notice/LineNotice.txt` 滚动公告（4 条），按 `m2server.linenoticeinterval` 定时轮播，首字符 R/G/B 控制颜色
- `ItemBox.txt` 宝箱奖励解析：`宝箱名 物品名 类型 数量`，按宝箱物品 Shape 归类；货币名（金币/元宝/声望/活跃/经验）
  注册为展示物品，领取时转为对应数值（`Player.GameGold`/`CreditPoint`/`GamePoint`/`Gold`/经验，随快照持久化）
- `!Setup.txt`：`ClearDropOnFloorItemTime`（地面物品消失时间）、`CanShoutMsgLevel`（千里传音等级）、
  `MonsterPowerRate`（怪物属性倍率）、`CastleTaxRate`、`HumanMaxGold`

## 47. 商店交互协议对齐（已完成）

- NPC 脚本 `[goods]` 段解析（112 个 `Market_def` 脚本）
- `SM_SENDGOODSLIST` 文本格式（`名称/分类/价格/库存/`，`Recog`=NPC 编号，`Param`=条目数）
- `CM_USERBUYITEM` 按 `body=EncodeString(物品名)`、`CM_USERSELLITEM` 按 `Param/Tag` 组合 MakeIndex 解析
- 仓库/修理/回收：`CM_USERSTORAGEITEM`、`CM_USERTAKEBACKSTORAGEITEM`、`CM_USERREPAIRITEM`、
  `CM_MERCHANTQUERYREPAIRCOST`、`CM_MERCHANTQUERYSELLPRICE` 全部改为 `Param|Tag<<16` + `EncodeString` 名称
- 25 个 GBK 编码文本（`ItemBox/MapInfo/MonSayMsg/Robot/StartPoint`、部分 `Market_def`/`Npc_def`/`MonItems`）已转为 UTF-8

## 脚本引擎兼容修正 (2026-12-30)

按真实 NPC/任务脚本补齐语法支持：

- `#IF` 独占一行、条件写在随后若干行（原实现只支持 `#IF <条件>` 同行写法）
- 条件关键字大小写不敏感（`check`/`CHECK`）
- 标签后的纯文本行按 `SAY` 处理（Mir2 NPC 脚本的常见写法）
- `<Sell/@sell>` 形式按钮行解析为 `BUTTON`
- `SET [n] v` / `check [n] v`：玩家任务标记读写（`Player.QuestFlags`）
- `skipBlock` 支持多个相邻 `#IF` 块（无 `#ENDIF`）与 `BREAK` 提前结束
- 对话文本中的 `<Sell/@sell>` 按钮会被提取为按钮列表，文本本身不再显示标记；
  `\` 续行会被去掉，多行对话合并为单行文本
- 标签前的价格/商品表元数据不再被当作对话输出
- 新增条件：`CHECKITEMW`（穿戴）、`CHECKBAGGAGE`（背包空间）、`CHECKLUCKYPOINT`（幸运值）、
  `CHECKHUM <地图> <人数>`、`CHECKMONMAP <地图> <怪物> <数量>`、`CHECKDURA`/`CHECKDURAEVA`（耐久）、
  `CHECKGAMEPOINT`/`CHECKONLINE`/`CHECKMAPNAME`
- 新增命令：`MESSAGEBOX`、`GAMEPOINT +/- <n>`（活跃点）、`S0.GIVE/S0.SENDMSG` 等字符串变量目标命令
- 玩家新增 `GamePoint`（活跃点，随角色快照持久化）

## 46. 官方客户端文案编码修正（已完成）

- 聊天/系统/NPC/地图切换等文本 body 改为 `EncodeString`（6bit 编码），与客户端 `DecodeString` 对齐
- `SM_MERCHANTSAY` 改为 `npcName/文本` 格式、`Recog`=NPC ID，按钮以 `<文字/@标签>` 内嵌
- 实测可执行真实 `Market_def/1Bme-0.txt` 与 `MapQuest_def/Q1RedmoonEvil1.txt`

代码改动：

- 地图解析改为整文件读取 + 直接切片解析，`TMapCellInfo` 改为值类型（去掉未使用的 `ObjList`），内存从约 3 GB 降到约 450 MB
- 启动扫描 `maps/` 加载全部地图；地图名大小写不敏感
- 文本表加载支持 `Idx` 列、逗号/制表符自动识别、`ItemType` 按 `StdMode` 推导
- 魔法文本表支持 `Effect/DefSpell/DefPower/DefMaxPower/NeedL1..3/L1Train..3`
- 新增 `MonsterTemplateDB.LoadFromFile` 与 `envir/Monster.txt`

实测：启动约 2 秒，加载 744 张地图/336 种怪物/4495 刷新点/908 物品/110 技能，运行后 7,700+ 怪物，RSS 约 450 MB。

## 44. 官方客户端联调修正（已完成）

角色协议按 `SelectClient.pas` / `ClMain.pas` 对齐：

- `CM_QUERYCHR` body = `账号/认证码`
- `CM_NEWCHR` body = `账号/角色名/发型/职业/性别`
- `CM_SELCHR` body = `账号/角色名`
- `CM_DELCHR` body = `角色名`
- `SM_QUERYCHR`：`Recog`=角色数、`Tag`=1，body = `[*]名字/职业/发型/等级/性别/`
  （旧实现把长度写进了 body 前 2 字节，已修复）
- 新增 `parseCharName` / `parseNewCharBody`，兼容旧的定长测试包
- RunGate 修复：M2Server 未连接时收到的客户端消息入队，`GM_OPEN` 后按序转发

端到端验证（4 进程）：`loginsrv 15500`、`logingate 7000`、`rungate 7200`、`m2server 16000`
完成 `CM_QUERYCHR`/`CM_NEWCHR`/`CM_SELCHR`/`CM_TURN`/`CM_WALK`/`CM_HIT` 全链路。

## 46. 客户端协议全面对齐（已完成）

对照 `HeroMirClient` 实际客户端源码（`ClMain.pas`/`FState.pas`/`Actor.pas`/`PlayScn.pas`）修正协议细节：

- **RunGate body 边界**：入站仅 `DecodeBuffer` 前 16 字符消息头，body 原样转发；出站仅编码 12 字节消息头，body 由 M2Server 预编码一次（修复文本双重编码、`CM_STARTSTORE` 的 `/` 分隔 chunk 无法整段解码等问题）
- **入站 body**：M2Server 统一严格解码；登录/聊天/NPC/商店/摆摊/寄售/组队/行会/英雄背包等文本 body 均走 `DecodeBuffer`
- **入站消息字段**：`CM_CLICKNPC`/`CM_QUERYUSERNAME`/`CM_DEAL*`/`CM_DUEL*`/`CM_DROPGOLD`/`CM_MAGICKEYCHANGE`/`CM_HEROMAGICKEYCHANGE`/`CM_HEROTARGET`/`CM_HEROGROUPATTACK`/`CM_OPENITEMBOX`/`CM_REPAIRFIRDRAGON`/`CM_SENDSELLOFF*`/`CM_SENDCHANGEITEM`/`CM_STARTSTORE`/`CM_QUERYSTORE`/`CM_BUYSTOREITEM`/`CM_BUYSHOPITEM`/`CM_GETSELBOXITEM*` 等字段位置修正
- **空 body 交互**：交易/决斗 `CM_DEALTRY`/`CM_DUELTRY` 按角色朝向取面前玩家；组队创建要求目标玩家
- **出站编码与头字段**：ability/subability/health/gold/weight/durachange/useitems/bagitems/magiclist/items/items show-hide/hero ability/hero logon/movement action/group-guild chat/deal-duel/market/store 等按客户端 `DecodeString`/`DecodeBuffer`  expectations 对齐
- **商店/寄售**：`SM_SENDGOODSLIST`/`SM_SENDSELLOFFGOODSLIST` 头字段与编码层级、`SM_BUYITEM_SUCCESS`/`SM_USERSELLITEM_OK`/`SM_SENDBUYPRICE`/`SM_SENDREPAIRCOST`/`SM_USERREPAIRITEM_OK` 字段语义
- **ItemManager**：掉落物与 `TUserItem.MakeIndex` 同步

## 47. 官方客户端登录/选区链路（已完成）

- `LoginGate` 修复 `$` 分帧（粘包丢帧）并转发 LoginSrv `%idx/#...!$` 响应
- `LoginSrv` 按官方协议实现 `CM_QUERYSERVERNAME(107)`、`CM_SELECTSERVER(104)`、`CM_IDPASSWORD(2001)` 及对应 `SM_SERVERNAME(537)`、`SM_SELECTSERVER_OK(530)`、`SM_PASSOK_SELECTSERVER(529)`、`SM_PASSWD_FAIL(503)`；内存库首次登录自动建号
- `SelGate`（cmd/selserver）实现客户端协议到 M2Server 的桥接：解析 `#code+编码头+编码 body`，转发 `CM_QUERYCHR/NEWCHR/DELCHR/SELCHR`，还原响应为 `#+16 字符头+body+!`
- `RunGate` 识别首包 RunLogin（`**account/char/...`）并转发给 M2Server；出站去掉错误的 `#1` 前缀；允许客户端 code 位 1~9
- `M2Server`：`CM_SELCHR` 发送 `SM_STARTPLAY`（RunGate 地址）；新增 RunLogin 认证及 `startPlayerSession` 完整登录序列；`CM_QUERYCHR/NEWCHR/DELCHR` 从 body 解析账号并支持内存库自动建号与空角色列表
- 端到端验证：五进程模拟官方客户端完成服务器列表、选择服务器、账号登录、角色查询/创建/选择、RunGate 登录、`SM_NEWMAP/SM_LOGON/SM_ABILITY` 同步

## 49. 动作/施法协议修正（已完成）

- `CM_TURN/WALK/RUN/SITDOWN/HORSERUN/CM_HIT/CM_*HIT`：官方客户端使用 `Recog=MakeLong(X,Y)`、`Tag=dir`，已全部按此解析；移动/转身/奔跑广播携带编码的 `TCharDesc`，攻击类仅广播头字段
- `CM_SPELL`：`Tag`=魔法 ID、`Recog=MakeLong(目标X,目标Y)`、`Param/Series`=目标 actor ID，目标 actor 优先
- `CM_BUTCH`：`Recog`=怪物 ID、`Param=X`、`Tag=Y`、`Series=dir`
- `SM_SENDDETAILGOODSLIST`：`Recog=NPC`、`Param=数量`、`Tag=起始行`，body 外层 `EncodeString` 包裹 `编码Item + '/'`
- `SM_SENDUSERSTATE` body `EncodeBuffer`
- `SM_OPENITEMBOX_FAIL` Recog 错误码、`SM_GETSELBOXITEMNUM` Recog 格子索引
- 新增 `action_protocol_test.go` 回归测试

## 50. 实机联调与稳定性修复（已完成）

- 新增 `cmd/e2e_probe` 五进程官方封包回归工具，覆盖登录、动作、聊天、商店、仓库、装备、掉落/拾取、删除/恢复角色与重连持久化
- `CM_SAY` 入站 body 统一按 `EncodeString` 解码，聊天与 `@make/@drop/@shop` 等命令恢复
- 商人标签在脚本执行后继续处理：`@buy/@sell/@storage/@bigstorage/@getback/@biggetback/@repair`
- 仓库按 `CharID` 读写并纳入登录快照；`player persist` 恢复前清理旧仓库，避免重复
- 角色软删除：`CM_QUERYDELCHR` → `SM_FINDDELCHR`，`CM_RESTORECHR` → `SM_QUERYCHR`；`DeletedCharacterDB` 接口由内存/MySQL/SQLite 实现
- 修复 LoginGate/LoginSrv 空闲 30 秒断线、LoginGate 与 LoginSrv 连接自动重连
- 修复 GateSession 写超时只设置一次导致 30 秒后断连的问题（每次写前重置）
- 修复 `GetActorByID` 返回 typed-nil 导致怪物 AI panic

## 51. 账号/技能/升级/多客户端联调（已完成）

- LoginSrv：`CM_ADDNEWUSER`（174 字节 `TUserEntry`）、`CM_CHANGEPASSWORD`、`CM_UPDATEUSER` 及对应成功/失败响应
- 角色软删除：`CM_QUERYDELCHR`/`CM_RESTORECHR`/`SM_FINDDELCHR*`；`DeletedCharacterDB` 接口（内存/MySQL/SQLite）
- 技能：技能书学习、`SM_ADDMAGIC`、`CM_SPELL` 施法与 `SM_SPELL` 广播的实机验证
- 物品升级：`CM_SENDUPGRADEITEM` 完整分支与 `!Setup.txt` `ItemMaxStarCount`
- 寄售详情统一 `SM_SENDSELLOFFGOODSLIST` + `TClientSellItem`
- 修复 M2Server 自建 PlayerManager 与 actor 默认管理器不一致，在线玩家查询恢复正常
- GM 命令权限只校验最低权限；多客户端交易/组队/决斗实机通过

## 52. 地图连接点/战斗/寄售联调（已完成）

- 解析 `MapInfo.txt` 地图连接路线，新增 `GameMap.Gates`/`MapManager.AddMapRoute`
- `CM_WALK/CM_RUN/CM_HORSERUN` 进入连接点发送 `SM_CHANGEMAP`，切换地图并刷新视野
- 登录/换图广播玩家外观，`sendMapObjects` 发送同图其他玩家
- `@Mob` 使用真实模板、注册 MonsterManager 并生成到正面格子
- e2e 新增怪物击杀 `SM_DEATH`、寄售上架/列表/购买/到账验证
- 组队创建/加入/移除向全组广播 `SM_GROUPMEMBERS`
- `SM_OPENGUILDDLG` 补全公会名/指挥模式/公告/敌对/盟友 body
- 地图门：`CM_OPENDOOR` 按门索引开组并广播 `SM_OPENDOOR_OK`，`CanWalk` 考虑门状态；8 秒后自动关闭并广播 `SM_CLOSEDOOR`，新进入视野同步当前门状态
- `TCharDesc.AddStatus` 携带职业、沙巴克徽记、摆摊状态
- 地图对象出现/换图/登录时同步 `SM_USERNAME`
- M2Server 关闭时保存全部在线玩家
- 沙巴克总管对话使用真实城堡名

## 53. 行会创建/持久化（已完成）

- 商人对话框 `@@buildguildnow` 创建行会：金币/名称/重名校验，`SM_BUILDGUILD_OK`、`SM_CHANGEGUILDNAME`
- 行会成员加入与面板打开
- 行会数据从数据库加载、创建/变更后保存、关闭时保存
- 新增 GM `@AddGold` 与金币变化回调
- e2e 覆盖行会创建、名称同步、面板、成员加入、攻城登记/开始/停止、行会结盟
- GM `@CHANGESABUKLORD` 变更沙巴克所有者并同步成员 `SM_USERCASTLE`

## 54. 英雄系统补全（已完成）

- 脚本 `CREATEHERO`/`GIVEHERO`/`DELETEHERO`/`CLEARHERO` 与 `HAVEHERO`/`HERO.CHECKONLINE` 条件
- `CM_HEROLOGON` 使用已有英雄记录，不再自动免费创建；`CM_HEROLOGOUT` 保留记录
- 英雄完整数据纳入角色快照（背包/装备/魔法/位置/等级/经验/血蓝）
- 断线时英雄转离线并保存；e2e 验证创建、上线、下线、再次上线
- 寄售卖家取出金币 e2e

## 55. NPC 脚本引擎补全（已完成）

- 条件单参数默认 `>=`：CHECKGOLD/CHECKLEVEL/CHECKGAMEPOINT/CHECKPKPOINT/CHECKBANK
- `#ELSESAY` 正确解析为 ELSE+SAY
- `HERO.` 目标前缀：ADDSKILL/GIVE/CHANGELEVEL/HUMANHP/HUMANMP/CHECKJOB
- 动作 SENDCOLORMSG/CHANGEJOB/EXCHANGEMAP/GOHOME/ADDBATCH/BATCHMOVE/BATCHDELAY/HEROLOGOUT
- 条件 DAYTIME/DAYOFWEEK/ISADMIN
- 仓库脚本统一 CharID
- 新增脚本回归测试

## 56. 后续任务（按优先级）

### P0 协议与基础数据

1. ~~真实 `StdItem`/`Magic`/`MonDef` 数据加载~~ —— 已支持从数据库 `StdItems`/`Magic` 表、
   `envir/StdItem.txt`、`envir/Magic.txt`、内置表四级加载（见第 22 节）
2. `ItemUnit.pas`：随机属性（`GetItemAddValue`/`RandomUpgrade` 已完成）、reforging、物品描述
3. `Magic.pas` 技能特效：常用技能已按 MagicID 实现（见第 23 节），剩余为冷门技能与数值微调

### P1 玩法系统

1. 银行界面：源码 `BnkEngn.pas` 为空框架且无独立客户端协议，现通过 NPC 脚本实现存取金币
2.  ManageNPC（`g_ManageNPC`）与会员功能（`@Member`/`@Login`）：源码为商业化会员系统，客户端无对应入口
3. 婚姻流程的 NPC 面对面交互（`GetPoseCreate`）：已提供 `MARRY`/`DIVORCE` 脚本命令，客户端友好交互需按 NPC 脚本另行编排
4. 怪物 AI 细节：`AI_MODE_NORMAL/ATTACK/GUARD/FOLLOW/PATROL` 已实现，`AI3.pas`（`MemA/MemB` 问答库）在源码中从未实例化

### P2 内容扩展

1. 插件系统（`PlugIn.pas`）：源码通过 `LoadLibrary` 加载 `M2Server.dll` 的 Pascal ABI 钩子，
   源码树内不含任何插件 DLL，且该 ABI 无法在 Go 中复用，故不移植
2. 触发脚本中依赖缺失系统的标签：`@ScatterBagItems`（死亡散落背包）、`@ChangeItems`（物品交换）、
   `@AIStart`/`@AIStop`（个人机器人）、`@GotoDuelMap`（决斗地图）

### P3 收尾

1. 登录/网关完整状态机（`LoginEngn.pas`、`ServerClient.pas`）—— 核心流程已实现
2. DBServer 角色/物品/仓库落库 —— 角色快照已实现
3. 压测与协议回归测试 —— 已完成（基准测试 + 200 并发连接压测 + 畸形报文回归）

### 已核对但无需/无法移植的源码单元

**源码本身无实现或从未启用**

| 源码单元 | 说明 |
| --- | --- |
| `AI3.pas` | `TAI3` 问答库（`MemA/MemB`），源码中从未实例化 |
| `Mission.pas` | 仅 4 行，无实现 |
| `CM_THROW` / `CM_1005` / `CM_1017` / `CM_1042` | 服务端无对应处理逻辑 |
| `CM_SENDSELLOFFITEMLIST` | 仅服务端→客户端方向使用 |
| 跨服 `SS_204`/`SS_211`/`SS_212` | 源码中全部被注释 |

**已由 Go 原生实现覆盖**

| 源码单元 | 说明 |
| --- | --- |
| `ItemEvent.pas` | 地面掉落物（`pkg/game/item` 的 `ItemDrop`/拾取计时） |
| `MapPoint.pas` | 路径点管理（`pkg/game/map/pathfind.go`） |
| `FrnEngn.pas` | FrontEngine 数据库读写线程（`pkg/db`） |
| `OnlineMsg.pas`/`NoticeM.pas` | GM 广播/公告（GM 命令与系统消息已覆盖） |
| `AttackSabukWallConfig.pas` | GM 设置攻城行会/日期（城堡 GM 命令已覆盖） |
| `ObjGuard.pas`/`ObjAxeMon.pas` | 守卫 AI（`AI_MODE_GUARD`）与飞斧远程攻击 |
| `BnkEngn.pas` | 空框架，银行由 NPC 脚本实现 |
| 婚姻面对面交互 | `MARRY`/`DIVORCE` 脚本命令 |
| `CM_CLICKEVENTICON` | 源码 `CmdUserCmd` → 现路由到 QFunction 标签 |

**无法移植**

| 源码单元 | 原因 |
| --- | --- |
| `PlugIn.pas` | `LoadLibrary` 加载 Pascal 编译插件 DLL，源码树无 DLL，Go 无法复用该 ABI |
| `g_ManageNPC` 会员系统 | `@Member`/`@Login` 为商业化会员功能，客户端无入口 |
| `@AIStart`/`@AIStop` | 依赖个人机器人（`TAIPlayObject`）寻路托管，本移植未实现 |

## 57. 视野同步 / 决斗地图 / 物品升级脚本（已完成）

- 玩家视野增量同步：`VisibleActors`/`VisibleItems`/`VisibleDoors` 记录当前视野，行走/奔跑发送新进入对象的 `SM_TURN`+`SM_USERNAME` 与离开对象的 `SM_DISAPPEAR`；地面物品只同步 12 格内并处理 `SM_ITEMSHOW`/`SM_ITEMHIDE`；门状态同步 `SM_OPENDOOR_OK`/`SM_CLOSEDOOR`
- `spaceMovePlayer` 修复为 `SM_CHANGEMAP` 并广播旧图消失/新图出现、同步对象与血量
- `GameMap.Dueling/DuelTick` 与 `MapManager.GetDuelMap` 实现决斗地图预约/释放
- 脚本命令：`GETDUELMAP`（条件+动作）、`CLEARDUELMAP`、`GETDUELITEMS`、`CHANGEITEMNEWADDVALUE`、`CHANGEITEMS`、`MOV`/`MOVR`/`INC`/`DEC`、`LOCK`/`UNLOCK`（兼容忽略）；支持 `<$STR(S01)>` 变量替换
- 决斗确认要求空闲 `DUEL` 地图（无地图时提示并取消），确认后触发 `@GotoDuelMap`；死亡结算先 `Defeat` 再触发 `@Victory`/`@Defeat`，`GETDUELITEMS` 按源码由胜者领取押金与物品（背包满掉地）
- `CM_SENDCHANGEITEM` 记录 `UpgradeItemIndex`/`UpgradeItemName`，物品脚本更新后发送 `SM_SENDCHANGEITEM_OK` + `TClientItem`
- 新增 `cmd/m2server/view_sync_test.go`、`pkg/script/duel_actions_test.go` 与决斗地图单测

## 58. 动作应答与技能特效修复（已完成）

- RunGate 增加原始文本帧转发（6 字节头高位标记），M2Server 动作成功/失败回发 +GOOD/<tick> / +FAIL/<tick>，客户端 ActionLock 正常释放
- SM_MOVEFAIL 补齐玩家当前坐标/方向与 TCharDesc body
- SM_SPELL 仅发给其他玩家且 Series 使用技能 Effect；新增 SM_MAGICFIRE 与 SM_MAGICFIRE_FAIL，修复客户端施法等待与特效触发
- Magic.txt 加载保留数值 EffectType 原值（0..10），技能名/描述按 Pascal 短字符串编码
- 支持战士技能原始切换指令（+LNG/+ULNG、+WID/+UWID、+CRS/+UCRS、+FIR、+TWN）与野蛮冲撞位移；补齐 SM_*HIT 映射
- 新增 cmd/m2server/action_status_test.go 回归测试

## 59. NPC 脚本扩展与定时传送（已完成）

- 新增脚本条件：`EQUAL`/`LARGE`/`SMALL`/`GENDER`/`HOUR`/`MIN`/`UNIT`/`ISTAKEITEM`/`CHECKGROUPJOBBALANCE`
- 重写条件分段：`#IF` 支持多条非 CHECK 条件与内联条件（`EQUAL ... LARGE ...`）
- 新增动作：`RESET`、`PARAM1/2/3`、`MONGEN`、`MONCLEAR`、`MAP`、`TIMERECALL`、`BREAKTIMERECALL`、`RECALLMAP`、`TAKEW`、`PLAYDICE`、`GMEXECUTE`、`TAKECHECKITEM`
- 定时传送在 `processGameTick` 检查到期并通过 `spaceMovePlayer` 传送
- `Context` 增加 `NPCID/NPCMap/NPCX/NPCY` 与脚本参数、最近检查物品字段
- 新增 GM 命令 `@Realive [玩家]` 与 `actor.SendHealthChanged` 同步
- 新增 `pkg/script/script_extra_test.go` 回归测试

## 60. 怪物移动与显示修复（已完成）

- `MonsterTemplate` 新增 `RaceImg` 字段并解析 `Monster.txt` 的 `RaceImg` 列；`TMonster.GetFeature` 低字节改用 `RaceImg`、高字为 `Appr`
- NPC `GetFeature` 低字节改为 `RCC_MERCHANT`（`RC_ANIMAL`）
- 玩家/英雄 `GetFeature` 改为源码 `MakeHumanFeature` 布局（低字节 RaceImg=0、weapon、hair、dress，含装备 Shape 与性别）
- 怪物移动改用 `SM_WALK` 单步广播（避免客户端怪物基类不支持 `SM_RUN`），广播范围统一 12 格
- 怪物移动接入 `WalkSpeed`/`WalkStep`/`WalkWait` 节奏，追踪被阻挡时尝试相邻方向
- 怪物/英雄 `SM_HIT` 使用自身坐标，修复客户端攻击时角色位置跳到目标格
- 新增 `pkg/game/actor/monster_display_test.go` 与 `pkg/game/npc/npc_test.go` 回归测试

## 61. 复活黑屏与守卫 AI 修复（已完成）

- `respawnDeadPlayers` 的 `SM_NEWMAP` 补齐坐标与地图名 body，并补发 `sendMapInfo`，修复复活后客户端地图黑屏
- `NewMonsterFromTemplate` 对 `Race=11/112` 模板启用 `AI_MODE_GUARD`，包括 MonGen 刷出的 ArcherGuard；守卫不随机游走且只攻击 PK 玩家
- 城堡守卫与弓箭手启用 `AI_MODE_GUARD`
- `Distance` 改为 Chebyshev 距离，与源码 8 方向相邻攻击判定一致，修复怪物斜向相邻时踩到玩家格子
- 新增 `cmd/m2server/respawn_test.go` 及守卫 AI/斜向攻击回归测试

## 62. 小地图协议修复（已完成）

- `world_data.go` 新增 `miniMapIndexes` 映射与 `loadMiniMapsFrom`/`getMiniMapIndex`，解析 `envir/MiniMap.txt` 的 `地图名 编号`
- `handleWantMiniMap` 查询当前地图编号返回 `SM_READMINIMAP_OK`（`Param=编号`），未配置地图返回 `SM_READMINIMAP_FAIL`
- 新增 MiniMap.txt 解析与小地图请求回归测试
