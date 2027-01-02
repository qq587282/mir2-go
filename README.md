# Mir2-Go

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://golang.org/)
[![License](https://img.shields.io/badge/license-MIT-yellow.svg)](LICENSE)

使用 Go 语言重写的热血传奇2/3 (Legend of Mir 2/3) 游戏服务器引擎。

## 项目概述

Mir2-Go 是基于原 Delphi/Pascal 代码的分析，使用 Go 语言重新实现的热血传奇游戏服务器。项目保持了与原客户端的通讯协议兼容，可以直接连接官方热血传奇客户端。

### 技术特性

- **高性能**: 基于 Go 语言并发模型，支持高并发连接
- **模块化设计**: 清晰的模块划分，便于维护和扩展
- **协议兼容**: 完整实现 Mir2 通讯协议
- **数据库支持**: 支持 MySQL、SQLite、内存存储

## 环境
Go 安装目录在 D:\Program Files\go
移植源代码目录在 D:\code\mir2 

## 调试和调试
兼容源代码协议和客户端，保留移植前源代码游戏的玩法逻辑，每次修改有需要更新readme文件
客户端登录的端口是7000 其他服务器的端口必须和移植前代码一致
所有服务器的端口必须严格和移植源代码一致
所有服务器的逻辑和消息处理步骤必须和 移植前源代码一致
调试时需要设置超时，不要无限等待响应

## 端到端回归

启动 `loginsrv`、`m2server`、`logingate`、`selserver`、`rungate` 后运行：

```bash
go run ./cmd/e2e_probe
```

该工具使用官方客户端封包格式覆盖登录、动作、聊天、商店/仓库、装备、技能、掉落/拾取、交易、组队、决斗、寄售、地图连接点、行会与英雄流程；`go run ./cmd/e2e_probe hero` 可只跑英雄流程。

## 开发进度 (2026-05-01)

### 已完成功能
1. **LoginSrv (15500)** - 完整登录流程
   - ✅ 新连接建立 Session
   - ✅ 查询服务器列表 (CM_QUERYSERVERNAME 107)
   - ✅ 选择服务器 (CM_SELECTSERVER 104)
   - ✅ 登录验证 (CM_IDPASSWORD 2001)
   - ✅ 向 M2Server 发送 Session 认证消息 (SS_OPENSESSION)

2. **LoginGate (7000)** - 客户端连接网关
   - ✅ 新连接消息处理 (%N)
   - ✅ 查询服务器列表 (CM_QUERYSERVERNAME 107)
   - ✅ 选择服务器 (CM_SELECTSERVER 104)
   - ✅ 登录验证 (CM_IDPASSWORD 2001)
   - ✅ 6Bit 编码/解码
   - ✅ test_client 测试工具完善

3. **统一测试客户端 (mir2_test)**
   - ✅ 集成测试 LoginGate、LoginSrv、M2Server
   - ✅ 支持交互式测试流程
   - ✅ 详细的协议消息解析

4. **RunGate (7200)** - 游戏数据转发
   - ✅ 接收客户端连接
   - ✅ 解析 #1 格式的客户端消息
   - ✅ 实现了 TMsgHeader (20字节) 封装
   - ✅ 使用 GM_DATA 消息类型转发客户端数据
   - ✅ 6Bit 编码/解码实现

5. **M2Server (16000)** - 核心游戏服务器
   - ✅ 接收 RunGate 转发的客户端消息
   - ✅ 实现了 UnpackMsgHeader 解析 TMsgHeader
   - ✅ 处理 CM_QUERYCHR -> SM_SERVERVERSION
   - ✅ 处理 CM_SELCHR -> 创建临时角色
   - ✅ 发送 SM_STARTPLAY, SM_LOGON, SM_NEWMAP
   - ✅ 修复了 nil cfg 导致的 panic 问题
   - ✅ 支持客户端移动指令 (CM_TURN/CM_WALK/CM_RUN/CM_HIT)
   - ✅ 地图文件不存在时创建默认可行走地图

6. **协议实现**
   - ✅ TDefaultMessage (14字节) 结构
   - ✅ RUNGATECODE 头 (0xAA55AA55)
   - ✅ TMsgHeader (20字节) 用于 RunGate-M2Server 通信
   - ✅ GM_OPEN/GM_CLOSE/GM_DATA 消息类型
   - ✅ SS_OPENSESSION/SS_CLOSESESSION 消息
   - ✅ UnpackMsgHeader 函数解析网关头
   - ✅ 6Bit 编码/解码
   - ✅ TAbility 完整字段 (60字节)

### 移动指令修复 (2026-04-15)

#### 修复的问题
| 序号 | 问题描述 | 修复方案 | 文件位置 |
|------|----------|----------|----------|
| 1 | RunGate Ident 解析错误 | `decoded[4:6]` 读取 ident | cmd/rungate/main.go:293 |
| 2 | 测试客户端坐标发送错误 | `msg[6:8]=x, msg[8:10]=y` | cmd/mir2_test/main.go |
| 3 | handleWalk/Run 坐标解析错误 | `x=int(param), y=int(tag)` | cmd/m2server/main.go |
| 4 | broadcastMessage 未编码 | `network.EncodePacket()` | cmd/m2server/main.go:1004 |
| 5 | onMessage 不处理直接连接 | 检查 `len>=14` | cmd/m2server/main.go:196-247 |
| 6 | 默认地图未创建 | `createDefaultMap()` 1000x1000 | pkg/game/map/gamemap.go |

#### 测试结果
```
✅ CM_QUERYCHR (100) -> SM_QUERYCHR (520)
✅ CM_SELCHR   (103) -> SM_STARTPLAY, SM_LOGON, SM_NEWMAP
✅ CM_TURN     (3010) -> SM_TURN (10)
✅ CM_WALK     (3011) -> SM_WALK (11) x=289, y=618
✅ CM_RUN      (3013) -> SM_RUN (13) x=289, y=619
✅ CM_HIT      (3014) -> SM_HIT (14)
```

#### TDefaultMessage 格式 (14字节)
```
偏移  大小  字段     说明
0     4     Recog   标识符
4     2     Ident   消息ID
6     2     Param   参数1 (x坐标)
8     2     Tag     参数2 (y坐标)
10    2     Series  参数3
12    2     -       填充
```

### 怪物系统 + 游戏主循环 (2026-12-28)

#### 新增文件
| 文件 | 说明 |
|------|------|
| `pkg/game/actor/monster_template.go` | 怪物模板表（名称→种族/外观/属性/掉落），内置常见怪物 |
| `pkg/game/actor/mongen.go` | 怪物生成点（MonGen）加载与重生，支持 `envir/MonGen.txt` 与默认生成点 |
| `pkg/game/actor/monster_broadcast.go` | 怪物/玩家视野广播（移动/受击/死亡/掉落），由服务器层注入发送函数 |
| `pkg/game/actor/monster_test.go` | 怪物模板、生成、战斗、AI、广播单元测试 |

#### 主要改动
| 序号 | 改动 | 文件位置 |
|------|------|----------|
| 1 | 游戏主循环接入怪物/英雄/宠物处理与死亡复活 | cmd/m2server/main.go `processGameTick` |
| 2 | 玩家进入地图注册到 GameMap，断开时移除 | cmd/m2server/main.go `handleSelChar`/`onDisconnect` |
| 3 | 视野广播钩子 `actor.SendPacketToMap`/`SendPacketToActor` | cmd/m2server/main.go |
| 4 | 登录后下发地图内怪物与地面物品 | cmd/m2server/main.go `sendMapObjects` |
| 5 | 玩家攻击命中怪物（`StruckBy`） | cmd/m2server/main.go `attackTarget` |
| 6 | 怪物死亡触发经验/掉落/死亡广播，修复“怪物击杀玩家时自己死亡”的逻辑错误 | pkg/game/actor/monster.go |
| 7 | 物品掉落改为地面掉落并广播 `SM_ITEMSHOW`/`SM_ITEMHIDE` | pkg/game/actor/monster.go、cmd/m2server/main.go |
| 8 | 统一 M2Server 使用全局地图管理器 | cmd/m2server/main.go |
| 9 | 修正玩家经验公式（`ExpForLevel`），避免 0 经验升级 | pkg/game/actor/player.go |
| 10 | 召唤骷髅注册到地图 | pkg/game/skill/skill.go |

#### 怪物生成配置
支持从 `envir/MonGen.txt` 读取（不存在时使用内置默认生成点），格式：
```
地图名 X Y "怪物名" 范围 数量 重生分钟 [坐标集中度] [变色类型]
```
示例：
```
0 300 600 "鸡" 8 10 1
```

#### 测试结果
```
✅ 怪物模板查询/创建
✅ 怪物特征（Feature）编码
✅ MonGen 默认生成点生成怪物
✅ 怪物受击死亡、经验与掉落
✅ 怪物攻击玩家（不会误伤自己）
✅ 怪物视野广播包（SM_TURN）
✅ 怪物 AI 感知并攻击附近玩家
✅ 运行时：11 个生成点生成 75 只怪物
```

### 战斗/技能/交易/仓库/装备系统 (2026-12-28)

#### 技能系统
| 文件 | 说明 |
|------|------|
| `pkg/game/skill/cast.go` | 技能释放框架（耗蓝、单体/范围伤害、治疗、施毒、召唤、瞬移） |
| `pkg/game/skill/cast_test.go` | 技能释放测试 |

- 注册 `DefaultMagicSystem`，`handleSpell` 接入 `Cast`，广播 `SM_SPELL` 并更新蓝量。
- 覆盖火球/大火球/爆裂火焰/地狱火/灵魂火符/雷电/疾光电影/地狱雷光/圣言术/冰咆哮/冰旋风/霜冰冻/治愈/施毒/召唤骷髅/瞬息移动。
- 选角时按职业初始化技能（战士基本剑术/法师火球术/道士治愈术）。
- 登录下发技能列表 `SM_SENDMYMAGIC`。

#### 死亡处理
- `Player.Die`：死亡标记、10% 经验损失、PK 值、死亡广播 `SM_DEATH`。
- 死亡后 `respawnDeadPlayers` 复活到 home 地图。
- 修正“怪物击杀玩家时怪物自己死亡”的逻辑错误。

#### 交易系统
| 文件 | 说明 |
|------|------|
| `pkg/game/actor/trade.go` | 修正物品/金币转移逻辑（从背包移除、取消归还、完成交换） |
| `pkg/game/actor/trade_test.go` | 交易完整流程测试 |

- 接入 `CM_DEALTRY/DEALADDITEM/DEALDELITEM/DEALCHGGOLD/DEALEND/DEALCANCEL`。
- 响应 `SM_DEALMENU/DEALADDITEM_OK/REMOTEADDITEM/DEALCHGGOLD_OK/REMOTECHGGOLD/DEALSUCCESS`。

#### 仓库系统
- 修正 `SaveToStorage` 从背包移除物品。
- 接入 `CM_USERSTORAGEITEM/CM_USERTAKEBACKSTORAGEITEM`。

#### 装备穿脱
- `Player.TakeOnItem/TakeOffItem`：按物品类型放入装备栏、等级检查、替换旧装备、重算能力。
- 接入 `CM_TAKEONITEM/CM_TAKEOFFITEM`，发送 `SM_TAKEON_OK/TAKEOFF_OK` 并刷新能力/背包。
- 修复物品索引 0（木剑）被误判为空槽位的问题（改用 `MakeIndex` 判断）。

#### 基础消息
- `CM_QUERYUSERNAME` → `SM_USERNAME`
- `CM_QUERYBAGITEMS` → `SM_BAGITEMS`
- `CM_MAGICKEYCHANGE` → 更新技能快捷键
- `CM_ADJUST_BONUS` → 属性点分配（`TNakedAbility`）

#### 地图加载
- 修正 `.map` 地图文件解析：`BkImg/FrImg` 高位 `0x8000` 标记障碍。
- `CanWalk` 改为 `Flag == 0`，真实地图遮罩生效。

#### 测试结果
```
✅ 技能释放扣蓝/火球伤害/治愈回血/蓝不足失败
✅ 交易完成/取消/距离校验/重复物品校验
✅ 装备穿脱/替换/等级限制
✅ 地图加载障碍判定/缺省地图回退
✅ go build / go vet / go test 全部通过
```

### 英雄/修理/聊天系统 (2026-12-28)

#### 英雄系统
- `Hero.ProcessAI`：跟随主人、超出 12 格自动归位、搜索附近怪物、追击并攻击、死亡/受击广播。
- 新增 `Hero` 运行字段（`TargetID/WalkTick/AttackTick/SearchTick/HomeX/HomeY`）与 `GetCharDesc`。
- 新增 `GameMap.Heroes` 容器与 `AddHero/DelHero/GetHeroes`。
- 接入 `CM_HEROLOGON/CM_HEROLOGOUT/CM_HEROTARGET`，下发 `SM_HEROLOGON/SM_HEROLOGOUT`。
- 登录 `sendMapObjects` 同步视野内英雄。

#### 装备修理
- 接入 `CM_MERCHANTQUERYREPAIRCOST/CM_USERREPAIRITEM`。
- 修理价 = `Price / 3 / DuraMax * (DuraMax - Dura)`；普通修理降低最大耐久。
- 响应 `SM_SENDREPAIRCOST`、`SM_USERREPAIRITEM_OK/FAIL`，同步金币。

#### 聊天系统
- `handleSay` 重构：普通 `SM_HEAR`、私聊 `SM_WHISPER`、队伍 `~`→`SM_GROUPMESSAGE`、行会 `!`→`SM_GUILDMESSAGE`、喊话 `!!`→`SM_CRY`。
- 保留 `@drop/@make/@shop/@buy/@sell` 调试命令。

#### 测试结果
```
✅ 英雄跟随/搜索攻击/超距归位
✅ 聊天包构造与普通说话广播
✅ go build / go vet / go test 全部通过
```

### 行会/排行榜/怪物魔法/技能攻击 (2026-12-29)

#### 行会系统
- 接入 `CM_GUILDMEMBERLIST/CM_GUILDUPDATENOTICE/CM_GUILDUPDATERANKINFO`。
- `CM_GUILDADDMEMBER/CM_GUILDDELMEMBER` 改为真实加入/退出/解散逻辑。
- 新增 `guild.CancelGuild`。
- 成员列表格式 `#rankNo/*rankName/member1/...`，响应 `SM_SENDGUILDMEMBERLIST`。

#### 排行榜
- 接入 `CM_GETRANKING/CM_GETMYRANKING`，响应 `SM_SENGRANKING/SM_SENGMYRANKING_FAIL`。
- 主循环每 30 秒刷新等级/PK/财富排行。

#### 怪物魔法
- `TMonster.tryCastSkill`：按 `MonsterSkill` 冷却/射程施放，广播 `SM_SPELL` 并结算伤害。
- 怪物模板新增 `Skills`，为火焰蜥蜴/岩浆巨兽/冰霜巨兽/冰霜巨龙/魔龙/守护神配置技能。

#### 技能攻击与基础动作
- `CM_HEAVYHIT/CM_BIGHIT/CM_POWERHIT/CM_LONGHIT/CM_WIDEHIT/CM_FIREHIT/CM_CRSHIT/CM_TWINHIT` 映射为对应 `SM_*` 广播并结算攻击。
- `CM_SITDOWN` → `SM_SITDOWN`，`CM_SOFTCLOSE`、`CM_OPENDOOR` → `SM_OPENDOOR_OK`。

#### 查看玩家状态
- 接入 `CM_QUERYUSERSTATE`，响应 `SM_SENDUSERSTATE`（固定 1199 字节 `TUserStateInfo`：特征/名字/名字颜色/行会/职位 + 13 格装备 `TClientItem`）。
- 新增 `TStdItem.Pack`（80 字节）、`TClientItem.Pack`（88 字节）。

#### 测试结果
```
✅ 怪物技能施放/冷却
✅ TStdItem/TClientItem 字节布局
✅ go build / go vet / go test 全部通过
```

### 启动命令
```bash
# 终端1: 启动 M2Server
go run cmd/m2server/main.go

# 终端2: 启动 RunGate  
go run cmd/rungate/main.go

### 启动命令
```bash
# 终端1: 启动 M2Server
go run cmd/m2server/main.go

# 终端2: 启动 RunGate  
go run cmd/rungate/main.go

# 终端3: 运行测试客户端
go run cmd/full_login_test/main.go
```

### 项目结构

```
mir2-go/
├── cmd/                        # 应用程序入口
│   ├── logingate/             # 登录网关 - 客户端连接验证
│   ├── selserver/             # 服务器选择网关 - 区服选择
│   ├── rungate/               # 游戏运行网关 - 游戏数据转发
│   ├── m2server/              # 游戏主服务器 - 核心游戏逻辑
│   ├── loginsrv/              # 登录服务器 - 账号认证
│   └── dbsrv/                 # 数据库服务器 - 数据存储
│
├── pkg/                        # 核心包
│   ├── protocol/              # 通讯协议
│   │   ├── const.go           # 常量定义
│   │   ├── message_id.go      # 消息ID定义
│   │   ├── skill.go           # 技能ID定义
│   │   └── struct.go          # 协议数据结构
│   │
│   ├── network/               # 网络层
│   │   └── gate.go            # 网关服务器实现
│   │
│   ├── config/                # 配置管理
│   │   └── config.go          # 配置结构与加载
│   │
│   ├── game/                  # 游戏核心
│   │   ├── actor/             # 角色系统
│   │   │   ├── player.go      # 玩家对象
│   │   │   ├── monster.go     # 怪物对象
│   │   │   ├── group.go       # 队伍系统
│   │   │   ├── hero.go        # 英雄系统
│   │   │   ├── trade.go       # 交易系统
│   │   │   └── storage.go     # 仓库系统
│   │   │
│   │   ├── map/               # 地图系统
│   │   │   ├── gamemap.go     # 地图管理
│   │   │   └── pathfind.go    # A*寻路算法
│   │   │
│   │   ├── npc/               # NPC系统
│   │   │   └── npc.go         # NPC对象与脚本
│   │   │
│   │   ├── skill/             # 技能系统
│   │   │   └── skill.go       # 技能与魔法
│   │   │
│   ├── guild/             # 行会系统
│   │   └── guild.go       # 行会管理
│   │
│   │   ├── quest/          # 任务系统
│   │   │   └── quest.go    # 任务管理
│   │
│   │   ├── mail/           # 邮件系统
│   │   │   └── mail.go     # 邮件管理
│   │
│   │   ├── pet/            # 宠物/坐骑系统
│   │   │   └── pet.go      # 宠物管理
│   │
│   │   ├── ranking/        # 排行榜系统
│   │   │   └── ranking.go  # 排行榜管理
│   │
│   │   ├── castle.go          # 城堡系统
│   │   ├── event.go           # 事件系统
│   │   └── item/              # 物品系统
│   │       └── item.go        # 物品与装备
│   │
│   ├── db/                    # 数据库层
│   │   ├── db.go              # 数据模型定义
│   │   └── mysql.go           # MySQL/SQLite实现
│   │
│   ├── script/                # 脚本引擎
│   │   └── engine.go         # NPC脚本解析
│   │
│   └── utils/                 # 工具函数
│
├── config.yaml                # 配置文件
├── go.mod                     # Go模块文件
├── build.bat                  # Windows构建脚本
├── build.sh                   # Linux构建脚本
└── README.md                  # 项目文档
```

## 服务器架构

```
                    ┌─────────────────┐
                    │   客户端        │
                    └────────┬────────┘
                             │
              ┌──────────────┼──────────────┐
              │              │              │
        ┌─────▼─────┐  ┌────▼────┐  ┌──────▼─────┐
        │ LoginGate │  │SelGate  │  │ RunGate    │
        └─────┬─────┘  └────┬────┘  └──────┬─────┘
              │             │              │
              └──────┬──────┘              │
                     │                     │
               ┌─────▼─────┐          ┌─────▼─────┐
               │ LoginSrv │          │  M2Server │
               └─────┬─────┘          └─────┬─────┘
                     │                     │
               ┌─────▼─────┐          ┌─────▼─────┐
               │  DBServer │          │  DBServer │
               └───────────┘          └───────────┘
```

## 功能特性

### 已完成

| 模块 | 状态 | 说明 |
|------|------|------|
| 账号系统 | ✅ | 登录、注册、验证 |
| 角色系统 | ✅ | 创建、删除、选择角色 |
| 移动系统 | ✅ | 走路、跑步、传送 |
| 战斗系统 | ✅ | 物理攻击、技能释放 |
| 队伍系统 | ✅ | 组队、经验共享 |
| 英雄系统 | ✅ | 英雄创建、跟随战斗 |
| 物品系统 | ✅ | 背包、装备、交易 |
| 技能系统 | ✅ | 职业技能、魔法效果 |
| 怪物系统 | ✅ | AI行为、掉落物品 |
| 地图系统 | ✅ | 地图加载、寻路 |
| NPC系统 | ✅ | 对话、商店、脚本 |
| 脚本引擎 | ✅ | 条件判断、命令执行 |
| 数据库 | ✅ | MySQL/SQLite支持 |
| 行会系统 | ✅ | 创建、行会战、联盟 |
| 任务系统 | ✅ | 主线/支线/日常任务 |
| 邮件系统 | ✅ | 邮件收发、附件 |
| 宠物/坐骑系统 | ✅ | 宠物召唤、骑乘 |
| 排行榜系统 | ✅ | 等级/财富/PK排行 |

### 待完善

- [ ] (无)

## 快速开始

### 环境要求

- Go 1.21+
- MySQL 5.7+ (可选)

### 编译

```bash
# 克隆项目
git clone https://github.com/mir2go/mir2.git
cd mir2-go

# 下载依赖
go mod download

# 编译所有服务器
go build ./cmd/...

# 或使用构建脚本
./build.sh     # Linux/Mac
build.bat      # Windows
```

### 配置

编辑 `config.yaml`:

```yaml
servername: "Mir2 Server"
serverip: "0.0.0.0"
serverport: 7000

logingate:
  enable: true
  ip: "0.0.0.0"
  port: 7000
  maxconn: 5000

selgate:
  enable: true
  ip: "0.0.0.0"
  port: 7100
  maxconn: 5000

rungate:
  enable: true
  ip: "0.0.0.0"
  port: 7200
  maxconn: 10000

m2server:
  enable: true
  ip: "0.0.0.0"
  port: 6000

loginsrv:
  enable: true
  ip: "0.0.0.0"
  port: 5500

dbsrv:
  enable: true
  type: "memory"  # memory, mysql, sqlite
  ip: "127.0.0.1"
  port: 3306
  user: "root"
  password: ""
  database: "mir2"
```

### 运行

```bash
# 启动数据库服务器
./bin/dbsrv &

# 启动登录服务器
./bin/loginsrv &

# 启动登录网关
./bin/logingate &

# 启动选择网关
./bin/selgate &

# 启动运行网关
./bin/rungate &

# 启动游戏主服务器
./bin/m2server &
```

或使用启动脚本:

```bash
# Windows
start_servers.bat

# Linux
./start_servers.sh
```

## 协议说明

### 客户端消息 (CM_*)

| ID | 名称 | 说明 |
|----|------|------|
| 100 | CM_QUERYCHR | 查询角色列表 |
| 101 | CM_NEWCHR | 创建角色 |
| 102 | CM_DELCHR | 删除角色 |
| 103 | CM_SELCHR | 选择角色进入游戏 |
| 104 | CM_SELECTSERVER | 选择服务器 |
| 2001 | CM_IDPASSWORD | 登录验证 |
| 3010 | CM_TURN | 转身 |
| 3011 | CM_WALK | 走路 |
| 3013 | CM_RUN | 跑步 |
| 3014 | CM_HIT | 攻击 |
| 3017 | CM_SPELL | 施法 |
| 3030 | CM_SAY | 说话 |

### 服务器消息 (SM_*)

| ID | 名称 | 说明 |
|----|------|------|
| 520 | SM_QUERYCHR | 返回角色列表 |
| 521 | SM_NEWCHR_SUCCESS | 创建角色成功 |
| 10 | SM_TURN | 转身广播 |
| 11 | SM_WALK | 走路广播 |
| 14 | SM_HIT | 攻击广播 |
| 100 | SM_SYSMESSAGE | 系统消息 |
| 101 | SM_GROUPMESSAGE | 队伍消息 |

### 技能ID

| ID | 名称 | 职业 |
|----|------|------|
| 1 | 火球术 | 法师 |
| 2 | 治愈术 | 道士 |
| 3 | 基本剑术 | 战士 |
| 7 | 刺杀剑术 | 战士 |
| 10 | 雷电术 | 法师 |
| 13 | 灵魂火符 | 道士 |
| 26 | 烈火剑法 | 战士 |
| 249 | 隐身 | 刺客 |
| 250 | 烈火剑法 | 刺客 |
| 251 | 双斩 | 刺客 |

## 协议数据格式

### TDefaultMessage (14字节)

```
偏移  大小  字段     类型    说明
0     4     Recog    int32   标识符
4     2     Ident    uint16  消息ID
6     2     Param    uint16  参数1
8     2     Tag      uint16  参数2
10    2     Series   uint16  参数3
12    2     -        -       填充
```

### 数据包格式

```
偏移  大小  字段     类型     说明
0     4     Header   uint32   0xAA55AA55
4     2     Length   uint16   数据长度
6     N     Data     byte[]   消息数据
```

## 原型对比

| Delphi 单元 | Go 包 | 功能 |
|-------------|-------|------|
| Grobal2.pas | pkg/protocol | 常量/消息定义 |
| Envir.pas | pkg/game/map | 地图管理 |
| ObjActor.pas | pkg/game/actor | 角色对象 |
| ObjNpc.pas | pkg/game/npc | NPC对象 |
| ScriptEngn.pas | pkg/script | 脚本引擎 |
| Magic.pas | pkg/game/skill | 技能系统 |
| Guild.pas | pkg/game/guild | 行会系统 |
| Event.pas | pkg/game/event | 事件系统 |
| M2Share.pas | pkg/config | 全局配置 |

## 兼容性

本项目完全兼容原 Mir2 客户端，支持:

- 热血传奇2/3 客户端
- 英雄版本
- 刺客职业
- 自定义技能

## 贡献

欢迎提交 Pull Request! 请确保:

1. 代码遵循 Go 规范
2. 添加必要的注释
3. 更新相关文档

## 协议参考

原代码协议定义来源: `Source/Common/Grobal2.pas`

## 测试

### 测试客户端

项目提供了测试客户端工具，可以用于测试服务器连接:

```bash
# 编译测试客户端
go build -o bin/testclient ./cmd/testclient

# 运行测试
./bin/testclient
```

测试客户端会依次测试:
1. 协议握手 (CM_PROTOCOL)
2. 登录验证 (CM_IDPASSWORD)
3. 角色查询 (CM_QUERYCHR)
4. 角色选择 (CM_SELCHR)
5. 移动指令 (CM_TURN/CM_WALK/CM_RUN/CM_HIT)

### 客户端测试工具 (client_test)

新增的客户端测试工具专门用于测试 LoginSrv 的完整登录流程:

```bash
# 编译客户端测试工具
go build -o bin/client_test.exe ./cmd/client_test

# 运行测试 (需要先启动 loginsrv)
./bin/client_test.exe
```

测试流程:
1. 建立连接 (%N) - 创建session
2. 服务器列表查询 (CM_QUERYSERVERNAME 107)
3. 登录验证 (CM_IDPASSWORD 2001)
4. 选择服务器 (CM_SELECTSERVER 104)

### LoginGate 测试客户端 (test_client)

专门测试 LoginGate (7000) 的完整登录流程:

```bash
# 编译测试客户端
go build -o bin/test_client.exe ./cmd/test_client

# 运行测试 (需要先启动 logingate)
./bin/test_client.exe
```

测试流程:
1. 发送新连接消息 (%N) 建立Session
2. 查询服务器列表 (CM_QUERYSERVERNAME 107)
3. 选择服务器 (CM_SELECTSERVER 104)
4. 登录验证 (CM_IDPASSWORD 2001)

### 统一测试客户端 (mir2_test)

集成测试 LoginGate、LoginSrv、M2Server 三个服务:

```bash
# 编译统一测试客户端
go build -o bin/mir2_test.exe ./cmd/mir2_test

# 运行测试 (需要启动对应服务)
./bin/mir2_test.exe
```

测试流程:
1. **LoginGate (7000)** - 新连接、查询服务器、选择服务器、登录
2. **LoginSrv (15500)** - 完整登录流程测试
3. **M2Server (16000)** - 协议握手、角色查询/选择、移动/攻击测试

运行后会显示每一步的发送和接收数据，便于调试协议问题。

测试输出示例:
```
=== Mir2 完整流程测试客户端 ===

========================================
阶段1: 连接登录服务器 (15500)
========================================
已连接到 127.0.0.1:15500

--- 建立连接: 发送 %N<session>/<IP>$ ---
发送: 新连接消息 %N1/127.0.0.1$
收到 49 字节: ...
Login server packet format detected
Session ID: 0
Packet: #1<<<<<=`><<<<<<D<PrQnYbQnHNxlGqIaXcUaX_DkH<!
Decoded (31 bytes): ...
消息: Ident=537, Recog=0, Param=0, Tag=0, Series=2
  -> SM_SERVERNAME - 服务器列表: rver1/0/Server2/0

--- 测试1: 查询服务器列表 (CM_QUERYSERVERNAME 107) ---
发送: CM_QUERYSERVERNAME (107)
  完整包: '%0/#0<<<<<Bh<<<<<<<<<!$'
  写入 23 字节
收到 ...
消息: Ident=537, Recog=0, Param=0, Tag=0, Series=2
  -> SM_SERVERNAME - 服务器列表: rver1/0/Server2/0

--- 测试2: 登录验证 (CM_IDPASSWORD 2001) ---
发送: CM_IDPASSWORD (2001), account=testuser123
  完整包: '%0/#0<<<<<I@C<<<<<=X<YBQoYCQoUSDmH_HkXBAoXsYkXbLmH_H!$'
  写入 54 字节
...

--- 测试3: 选择服务器 (CM_SELECTSERVER 104) ---
发送: CM_SELECTSERVER (104), serverIndex=0
  完整包: '%0/#0<<<<<B\<<<<<<<L<0!$'
  写入 24 字节
收到 ...
消息: Ident=530, Recog=0, Param=0, Tag=0, Series=0
  -> SM_SELECTSERVER_OK - 服务器地址: 127.0.0.1:7200
```

### 手动测试

1. 启动所有服务器:
   ```bash
   ./start_servers.bat
   ```

2. 使用官方 Mir2 客户端连接服务器

3. 如果遇到问题，检查服务器日志获取详细信息

## 协议数据格式

### 数据包格式 (RUNGATECODE)

客户端与服务器之间的通讯使用 RUNGATECODE 封装:

```
偏移  大小  字段     类型     说明
0     4     Header   uint32   0xAA55AA55 (RUNGATECODE)
4     2     Length   uint16   数据长度 (不含Header和Length本身)
6     N     Data     byte[]   消息数据
```

### TDefaultMessage (14字节)

```
偏移  大小  字段     类型    说明
0     4     Recog    int32   标识符
4     2     Ident    uint16  消息ID
6     2     Param    uint16  参数1
8     2     Tag      uint16  参数2
10    2     Series   uint16  参数3
12    2     -        -       填充
```

### 完整数据包示例

```
偏移  大小  字段
0     4     RUNGATECODE (0xAA55AA55)
4     2     Length (数据长度)
6     14    TDefaultMessage
20    N     消息体数据
```

## 协议说明

测试客户端会依次测试:
1. 协议握手 (CM_PROTOCOL)
2. 登录验证 (CM_IDPASSWORD)
3. 角色查询 (CM_QUERYCHR)
4. 角色选择 (CM_SELCHR)
5. 移动指令 (CM_TURN/CM_WALK/CM_RUN/CM_HIT)

### 手动测试

1. 启动所有服务器:
   ```bash
   ./start_servers.bat
   ```

2. 使用官方 Mir2 客户端连接服务器

3. 如果遇到问题，检查服务器日志获取详细信息

## 寄售/集市系统 (2026-12-29)

移植自 `M2Engine/SellEngn.pas` 与 `ObjNpc.pas` 的 `TMerchant` 寄售相关方法。

- 新增 `pkg/game/market`：寄售引擎（全量/按角色/按物品名/按类别索引、分页、税金、过期清理、JSON 持久化）
- 新增 `cmd/m2server/market_handlers.go`：上架、购买、查询、取回金币
- 支持客户端协议：
  - `CM_SENDSELLOFFITEM (4004)` 上架，`body` 为 `物品名/价格`
  - `CM_SENDBUYSELLOFFITEM (4005)` 购买
  - `CM_SENDQUERYSELLOFFITEM (4006)` 物品详情
  - `CM_SENDSELLOFFGOODSLIST (20008)` 集市列表（0 全部 / 1 衣服 / 2 武器 / 3 首饰 / 4 护身符 / 5 其他 / 6 我的 / 7 已售 / 8 搜索）
  - `CM_SENDGETSELLITEMGOLD (20013)` 取回已售金币
- 配置项（`config.yaml`）：
  ```yaml
  market:
    taxrate: 10      # 寄售税金百分比
    maxcount: 10     # 每个角色最多上架数量
    datadir: "Market_SellOff"
  ```
- 数据文件：`Market_SellOff/UserSellOff.json`

## 协议修正 (2026-12-29)

源码 `M2Engine/Grobal2.pas` 使用 `HEROVERSION = 1`，因此物品相关结构按英雄版布局实现：

| 结构 | 修正前 | 修正后 |
| --- | --- | --- |
| `TStdItem` | 80 字节 | 141 字节 |
| `TUserItem` | 60 字节 | 74 字节（新增 `btValue2`） |
| `TClientItem` | 88 字节 | 149 字节 |
| `TClientSellItem` | - | 172 字节 |
| `TUserStateInfo` | 1199 字节 | 1992 字节 |

同时修正：

- `TStdItem.Name` 改为 Pascal 短字符串（长度前缀），此前物品名会导致客户端解析错位
- 新增 `pkg/protocol/encode6bit.go`：`Encode6BitBuf`/`Decode6BitBuf`、`EncodeBuffer`、
  `DateTimeToDouble`/`DoubleToDateTime`、`GetDayCount`、`SetPascalString`/`PascalString`
- 删除 `cmd/m2server/main.go` 中未使用且存在运算符优先级问题的 `encodeString`

模块移植进度与后续任务见 [PORTING_PLAN.md](doc/PORTING_PLAN.md)。

## 决斗系统 (2026-12-29)

移植自 `M2Engine/DuelEngn.pas` 与 `ObjActor.pas` 的决斗相关流程。

- 新增 `pkg/game/duel`：决斗记录（双方押金、胜负、赌注物品）、`Defeat`/`Settle` 结算、
  JSON 持久化（`Duel_DuelOff/Duel.json`）
- 新增 `cmd/m2server/duel_handlers.go`：决斗请求、增删赌注、修改押金、确认、取消、死亡结算
- 支持客户端协议：`CM_DUELTRY (4078)`、`CM_DUELADDITEM (4079)`、`CM_DUELDELITEM (4080)`、
  `CM_DUELCANCEL (4081)`、`CM_DUELCHGGOLD (4082)`、`CM_DUELEND (4083)` 及对应
  `SM_DUEL* (4084-4096)`
- 玩家死亡时若存在决斗关系，胜者获得双方押金与全部赌注物品

## 玩家摆摊 / 物品组 / 地图标记 / 掉落物 (2026-12-29)

- 玩家摆摊（`pkg/game/actor/store.go`、`cmd/m2server/store_handlers.go`）：
  `CM_STARTSTORE (5115)`、`CM_STOPSTORE (5116)`、`CM_QUERYSTORE (5117)`、
  `CM_BUYSTOREITEM (5121)`，摊位物品保留在背包，仅 `OPENSTORE` 地图允许摆摊
- 物品组/套装（`pkg/game/item/group.go`）：读取 `envir/GroupItems.txt`，
  按穿戴部位匹配并应用 `FLD_RATE1..20` 百分比加成与 `FLD_FLAG1..20` 特殊状态
- 地图标记（`pkg/game/map/mapinfo.go`）：解析 `envir/MapInfo.txt`，
  进入地图时发送 `SM_SENDSNOW (5113)`、`SM_SENDM3FOG (5219)`
- 地面掉落物（`pkg/game/item`）：归属保护（默认 2 分钟）、限时物品按 `MaxDate` 过期、
  掉落物默认 1 小时后清理

## 物品随机属性与文本数据表 (2026-12-29)

- 移植 `ItmUnit.pas` 随机属性：`pkg/game/item/addvalue.go`
  - `CalcAddValue` / `MakeStdItem` 按 `StdMode` 叠加 `btValue`/`AddValue`（含神圣属性、需求等级/力量）
  - `RandomUpgrade` 生成随机属性，概率取自源码默认值；怪物掉落装备时自动生成
  - 背包/装备/交易/寄售/摊位/决斗的 `TStdItem` 统一经 `item.MakeStdItem` 生成
- 数据表加载（可选，缺失时使用内置表）：
  - `envir/StdItem.txt`：物品定义 CSV
  - `envir/Magic.txt`：魔法定义 CSV

- 特殊怪物（`ObjAxeMon.pas`）：`pkg/game/actor/monster.go` 新增 `RangedAttack`/`AttackMax`/`AttackCount`，
  飞斧远程攻击（7 格内、连续 2 次后概率重置）并广播 `RM_FLYAXE (10202)`；
  `AI_MODE_GUARD` 守卫只追击 `PKPoint > 0` 的玩家

## 沙巴克攻城（部分完成）(2026-12-29)

- `pkg/game/castle_war.go`：攻城登记、开战/结束状态机、占宫判定与归属转移、税收、
  战区判定、JSON 持久化（`envir/Castle_<id>.json`）、`CastleConfig.txt` 配置
- `cmd/m2server/castle_handlers.go`：启动加载、每 10 tick 推进状态机与王宫占宫检查、
  关闭时保存、全服广播钩子
- GM 命令：`@REGCASTLE`、`@STARTCASTLE`、`@STOPCASTLE`、`@CASTLEINFO`
- `actor.Player.SendMessage` 现通过 `actor.SendMessageToPlayer` 钩子下发系统消息，
  `@` 开头的 GM 命令在 `handleSay` 中统一分发

## 角色数据持久化 (2026-12-29)

- `cmd/m2server/player_persist.go`：角色完整快照（等级/经验/金币/HP/MP/坐标/朝向/PK/发型、
  背包、穿戴装备、技能、仓库物品与金币）以 JSON 写入 `PlayerData` 字段
- 选角登录时恢复，断开连接与关服时保存；`@` 命令与商店等改动自动落库

## 城堡防御与总管 NPC (2026-12-29)

- `pkg/game/castle_defense.go`：城门/城墙/守卫/弓箭手耐久与状态、和平期城墙免疫、
  开门/关门广播 `SM_OPENDOOR_OK (612)` / `SM_CLOSEDOOR (614)`、`CastleDefense_<id>.json` 持久化
- 沙巴克总管 NPC（ID 100）：`@攻城登记`、`@收取税金`、`@城门开关`、`@攻城状态`
- `CM_OPENDOOR` 增加城门权限校验
- `pkg/game/item/addvalue.go` 新增 `GetNewValue` / `UpgradeItemValue` / `UpgradeItemValueX`
  （炼金石与装备升级）

## NPC 脚本引擎 (2026-12-29)

- `pkg/script/runner.go`：带玩家/NPC 上下文的脚本执行器
  - `RunScript` / `RunScriptAt`，支持 `IF/ELSE/ENDIF`、`GOTO`、`CALL/RETURN`、`CLOSE`、`BREAK`
  - `SAY`、`BUTTON`、`GIVE`、`TAKE`、`MAKE`、`DESTROY`、`REPAIR`、`UPGRADE`、`MAPMOVE`、
    `KICK`、`SETVAR`、`CMPVAR`
  - 条件：`CHECKLEVELEX`、`CHECKGOLD`、`CHECKITEM`、`CHECKGENDER`、`CHECKJOB`、
    `CHECKPKPOINT`、`CHECKINMAP`、`CHECKRANGE`、`CHECKDEAD`、`CHECKSKILL`、`CHECKONLINE`、
    `CHECKQUEST`、`CHECKRIDING`、`CHECKSTORE`、`CHECKHERO`、`CHECKGROUP`、`CHECKGUILDMEMBER`、`RANDOM`
- `cmd/m2server/npc_script.go`：点击 NPC 时执行 `envir/Npc_<NPC名>.txt`，选择选项后按标签继续

## 机器人 (2026-12-29)

- `pkg/game/robot`：移植 `ObjRobot.pas` 的定时脚本机器人
  - `envir/Robot_def/<名称>.txt`，`ROBOT_AUTORUN RUNNPC_LABEL RUNONMIN 5 @work`
  - 支持 `RUNONWEEK/RUNONDAY/RUNONHOUR/RUNONMIN/RUNONSEC` 与 `DAY/HOUR/MIN/SEC` 间隔
  - 机器人拥有独立角色数据（背包/金币），脚本复用 NPC 脚本引擎
- 服务端启动加载 `envir/Robot_def`，主循环每秒推进；GM 命令 `@RELOADROBOT`
- 脚本引擎新增 `OPENSHOP`、`SENDDEALMENU`、`SENDUPGRADEMSG`、`REVIVE`、
  `GIVEHORSE`/`TAKEHORSE`、`GIVEHERO`/`CLEARHERO`、`CLEARSKILL`

## 状态效果系统 (2026-12-29)

- `pkg/game/actor/status.go`：移植 `m_wStatusTimeArr` 状态系统
  - 16 种状态（毒/冰冻/石僵/禁魔/禁动/加速/隐身/防御/魔防/魔法盾/护身/失明/混乱/魔法强化）
  - `MakeStatus`/`ClearStatus`/`ClearAllStatus`/`HasStatus`/`ProcessStatus`
  - 冰冻/石僵禁止移动与施法，隐身对怪物不可见，防御/魔法盾减免伤害，Rage 提升攻击
  - 主循环每秒推进状态；脚本支持 `SETSTATUS <状态> <强度> <秒>` / `CLEARSTATUS <状态>`

## 个人机器人 (2026-12-29)

- `pkg/game/robot/play_robot.go`：移植 `ObjPlayRobot.pas`
  - `envir/Robot.txt`：`<角色名> <脚本名> 1`
  - 按玩家记录执行时间；`RobotEnabled`（`TIMEOPEN`/`TIMECLOSE`）控制开关
  - 服务端每秒为开启机器人的在线玩家推进；GM 命令 `@RELOADPLAYROBOT`
- 脚本引擎新增 `RECALLGROUP`（召回队员）、`CLEARPET`（收回宠物）、`FORMATMSG`

## Mir3 特殊怪物能力 (2026-12-29)

- `pkg/game/actor/monster_ability.go`：移植 `ObjMonMir3.pas` 的特殊怪物 AI
  - 治疗光环、闪电（禁魔）、范围攻击、雷击、群攻、毒素、反伤、地震眩晕
  - `SpecialAbilityConfig`（间隔/范围/概率/强度/毒素），按怪物名称自动赋予
  - 特殊能力接入 `AI_Attack` 与 `StruckBy`（反伤），治疗者接入 `AI_Idle`

## 城堡守军与外部脚本 (2026-12-29)

- `pkg/game/castle_guard.go`：启动时把 4 名守卫 + 12 名弓箭手生成到王宫地图（记录怪物 ID，
  支持精确移除），攻城开始时补充生成
- 脚本引擎支持 `CALL <文件> <标签>` / `PERFORM <文件> <标签>` 跨文件调用
  （`script.ExternalScriptLoader`，服务端从 `envir/` 加载并复用缓存，带递归保护）

## 银行与脚本细节 (2026-12-29)

- 银行：脚本命令 `SAVEGOLD`/`GETGOLD`/`VIEWGOLD` + 条件 `CHECKBANK`（基于仓库金币），
  示例 `envir/Npc_银行管理员.txt`
- `#ACT`/`#ELSEACT` 动作块标记支持
- `SENDMSG <类型> <文本>`：全服广播 / 带前缀广播 / 行会消息 / 系统消息 / 对话，
  支持 `%s`/`%x`/`%y`/`%m`/`%d` 占位符
- `CHANGEMODE <1|2|3> <0|1>`：管理员/超人/观察者模式

## 协议修正：TDefaultMessage 12 字节 (2026-12-29)

源码 `Common/Grobal2.pas` 的 `TDefaultMessage` 为 12 字节，而实现此前使用 14 字节（含 2 字节填充），
所有消息体偏移错位 2 字节。现已统一为 `protocol.SizeDefaultMessage = 12`，并修正
`cmd/m2server`、`cmd/loginsrv`、`cmd/rungate`、测试客户端与 `pkg/network` 的相关偏移；
同时把 `cmd/logingate`、`cmd/loginsrv`、`cmd/rungate` 与全部测试工具的 6bit 编解码统一到
`protocol.EncodeBuffer/DecodeBuffer`（旧实现存在 `&0x3F+0x3C` 运算符优先级错误）。
新增协议与包布局回归测试；`bin/` 下各服务与工具均可正常编译，M2Server 启动验证通过。

## 跨服消息与最终回归 (2026-12-29)

- 源码中 `SendServerGroupMsg(SS_204/211/212)` 全部被注释，跨服广播实际未启用；
  仅保留 `SS_OPENSESSION`/`SS_CLOSESESSION` 会话绑定与解绑（已加测试覆盖）
- 全量回归：`gofmt`、`go vet`、`go build ./...`、`go test ./...` 全绿；
  `bin/` 下 5 个服务与全部测试工具编译通过，M2Server 启动验证通过

## 物品/魔法数据支持数据库加载 (2026-12-29)

原始服务端的数据表就是 SQL（`StdItems` / `Magic`），因此 **SQLite 完全可用**：

- `pkg/db` 新增 `QueryMap`（MySQL/SQLite 共用实现，Memory 明确报错回退）
- 启动时优先 `SELECT * FROM StdItems` / `SELECT * FROM Magic`，失败再回退
  `envir/StdItem.txt`、`envir/Magic.txt`，最后用内置表
- 若用 SQLite 但 `CGO_ENABLED=0`，会提示需开启 cgo 或改用 mysql/memory

## 魔法特效按 MagicID 扩展 (2026-12-29)

- `pkg/game/skill/magic_by_id.go`：按 MagicID 实现魔法盾、神圣战甲、隐身、抗拒火环、
  野蛮冲撞、狮子吼、群体治疗、召唤（骷髅/神兽/月灵）、战意/魔法强化/终极强化、
  展现弱点、火系范围魔法等
- `ApplyEffect` 优先按 MagicID 派发，未命中再按元素类型处理
- `LoadExtendedMagics` 补齐内置魔法表；`distance` 使用切比雪夫距离，`pushAway` 处理击退

## 近战技能实现 (2026-12-29)

- `cmd/m2server/melee_skill.go`：重击/坚强击/攻杀/刺杀/半月弯刀/烈火剑法/双龙斩/交叉斩
  - 耗蓝校验（需已学技能、MP 足够）
  - 伤害倍率与范围：正面 1 格、直线 2 格（刺杀）、周围 8 格（半月/交叉）
  - 受 Rage 攻击加成与目标物理减免影响
- `findActorAnywhere` 支持按地图回退查找对象，避免未注册对象结算失败
- `getMap` 在 `MapMgr` 未初始化时回退全局地图管理器

## 召唤物管理与延迟范围伤害 (2026-12-29)

- `pkg/game/actor/summon.go`：召唤物归属（`SummonOwnerID`）、到期时间、主循环清理、
  玩家下线清除（`DismissSummons`）
- `pkg/game/skill/pending.go`：延迟范围伤害（`ScheduleArea` / `ProcessPending`），
  流星火雨 600ms、火域 400ms，落地时广播 `RM_MAGICFIRE` 并对范围内目标结算

## 召唤物跟随与剩余技能 (2026-12-29)

- 召唤物跟随主人（2 格内待命、12 格外传送），主人死亡后停止跟随
- 新增技能：冰锥/红 strike/开天斩减速、吸血、镜像、诅咒、净化、复活、空间锁定、召唤召回

## `#SAY` 区块与 `SENDMSG` 颜色 (2026-12-29)

- `#SAY` 后连续纯文本行合并为一段对话，遇到命令关键字/空行/标签结束
- `SENDMSG 5/6/7` 映射红/绿/蓝前景色，经 `sendSystemMessageColor` 写入
  `SM_SYSMESSAGE` 的 `Param`/`Tag`

## `#ACT`/`#ELSEACT` 多分支 (2026-12-29)

- `#IF` 为假时跳过 `#ACT` 块并执行 `#ELSEACT`；为真时顺序执行并在 `#ELSEACT` 处跳过 else 分支
- 支持无 `#ELSEACT` 的写法与嵌套分支

## 项目规模与验证状态 (2026-12-29)

- 92 个 Go 源文件、57 个测试文件、302 个测试函数，约 33,700 行
- `gofmt` 无差异、`go vet` 无告警、`go build ./...` 通过、`go test -count=1 ./...` 11 个包全绿
- `bin/` 下 5 个服务（m2server/loginsrv/logingate/rungate/selserver）与全部测试工具可编译
- M2Server 启动验证：地图加载、怪物生成、城堡（守军 16）、机器人、NPC 脚本、银行示例脚本

## 压测与性能基准 (2026-12-29)

- 新增基准测试：协议 Pack/Unpack（0 allocs）、6bit 编解码、`TUserItem`/`TClientItem`、
  网络包编解码、怪物 `Think`/索敌、状态推进、能力重算、脚本执行/解析
- 并发压测：200 客户端 × 5 条消息全部到达；`MaxSessions` 上限正确拒绝超额连接

## MonGen.txt 解析兼容 (2026-12-29)

- 支持带空格的怪物名（引号内空格保留）
- 支持 `loadgen <文件名>` 引入 `envir/MonGen/` 分文件（4 层递归保护）
- 字段顺序与 `LocalDB.pas` 一致；新增示例 `envir/MonGen.txt`

## 热重载 GM 命令 (2026-12-29)

- `@RELOADNPC`：清空 NPC 脚本缓存
- `@RELOADMONGEN`：重新加载 `envir/MonGen.txt`
- `@RELOADITEM`：重新加载物品/魔法表（数据库 → 文本 → 内置）

## 脚本 `CALL` 返回位置修复 (2026-12-29)

- 调用外部脚本前保存 `CurScript`/`CurLine`，返回后恢复
- 返回后显式推进到下一行，修复重复执行同一 `CALL` 导致的死循环
- 支持在 `#IF`/`#ACT` 分支内调用，返回后继续执行后续行

## 英雄背包/装备与行会同盟 (2026-12-29)

- 英雄背包：查询/穿戴/脱下/服药/丢弃、主仆背包互转、直接穿脱
  （`CM_QUERYHEROBAGITEMS`、`CM_HEROTAKEONITEM`、`CM_HEROTAKEOFFITEM`、`CM_HEROEAT`、
  `CM_HERODROPITEM`、`CM_MASTERBAGTOHEROBAG`、`CM_HEROBAGTOMASTERBAG`、
  `CM_HEROTAKEONITEMFROMMASTER`、`CM_HEROTAKEOFFITEMTOMASTER`）
- 行会同盟：`CM_GUILDALLY` / `CM_GUILDBREAKALLY`，`AddAlly`/`DelAlly` 改为双向维护

## 剩余客户端消息补齐 (2026-12-29)

- NPC 回收价查询（`CM_MERCHANTQUERYSELLPRICE`）、商品详情（`CM_USERGETDETAILITEM`）
- 合成（`CM_USERMAKEDRUGITEM`，3 种配方）
- 小地图（`CM_WANTMINIMAP`）、等级排行（`CM_QUERYUSERLEVELSORT`）
- 骑马移动（`CM_HORSERUN`）、异常检测提示（`CM_SPEEDHACKUSER`）
- `broadcastMessage` 在无 `server` 时回退到地图广播

## 宝箱系统 (2026-12-29)

- `CM_OPENITEMBOX` / `CM_GETSELBOXITEMNUM` / `CM_GETSELBOXITEM` / `CM_GETBACKITEMBOX`
- 9 格随机奖励（木/银/金宝箱物品池），可逐格领取或整箱取回
- `TClientBoxItem`（143 字节）与 6bit 编码的格子列表

## 屠宰系统 (2026-12-29)

- `CM_BUTCH (1007)`：屠宰动物尸体获得「兽皮」「生肉」，皮革耗尽后尸体风干为骷髅
- 新增物品「兽皮」「生肉」（`EnsureButcherItems` 幂等注册）
- 广播 `RM_BUTCH`/`RM_SKELETON`，回复 `SM_BUTCH`

## 连续施法与英雄协同 (2026-12-29)

- `CM_STARTSERIESPELL`/`CM_STOPSERIESPELL`：连续施法（每秒一次，MP 不足自动停止）
- `CM_SENDFINDITEMINFO`：按名称查询物品信息
- `CM_HEROGROUPATTACK`：英雄协同攻击；`CM_HEROMAGICKEYCHANGE`：英雄技能快捷栏
- `CM_SENDSEARCHSELLITEM`：集市搜索别名

## 玩家商店消息 (2026-12-29)

- `CM_OPENSHOP (9000)`：查看指定玩家摊位的商品列表（复用 `SM_USERSTOREITEMS`）
- `CM_BUYSHOPITEM (9002)`：购买摊位商品，金币/物品双向转移，
  回复 `SM_BUYSHOPITEM_SUCCESS (9003)` / `SM_BUYSHOPITEM_FAIL (9004)`

## 客户端消息缺口最终核对 (2026-12-29)

- 159 个 `CM_*` 全部核对：133 个已在 M2Server 分发，19 个属登录/网关职责，
  7 个源码无服务端逻辑
- 新增 `CM_REPAIRFIRDRAGON`（英雄火龙鳞修理装备）
- 自定义 `*HIT` 系列技能消息统一走 `handleSkillHit`

## 健壮性与畸形报文回归 (2026-12-29)

- `ensureSession` 统一会话数据创建，`SessionMap`/`Sessions` 全局表增加 nil 保护
- `onMessage` 对短包、`RUNGATECODE` 头、随机字节不 panic
- 协议解码对空包/截断包返回 nil，`EncodePacket` → `decodeDefault` 往返一致
- 新增 `cmd/m2server/robustness_test.go`（畸形包、随机字节、未知 ident、协议截断、编码往返）

## 源码核对后确认无需/无法移植 (2026-12-29)

### 源码本身无实现或从未启用

| 源码单元 / 消息 | 说明 |
| --- | --- |
| `AI3.pas` | `TAI3` 问答库（`MemA/MemB`），源码中从未实例化 |
| `Mission.pas` | 仅 4 行，无实现 |
| `CM_THROW (3005)` | 只在客户端 `Actor.pas`/`Main.pas` 处理，服务端无逻辑 |
| `CM_1005` / `CM_1017` / `CM_1042` | 源码中无对应处理分支 |
| `CM_SENDSELLOFFITEMLIST` | 仅服务端→客户端方向使用 |
| 跨服 `SS_204` / `SS_211` / `SS_212` | 源码中全部被注释，仅保留 `SS_OPENSESSION`/`SS_CLOSESESSION` |

### 已由 Go 原生实现覆盖

| 源码单元 | Go 对应实现 |
| --- | --- |
| `ItemEvent.pas`（地面掉落物） | `pkg/game/item` 的 `ItemDrop` 与拾取计时 |
| `MapPoint.pas`（路径点） | `pkg/game/map/pathfind.go` |
| `FrnEngn.pas`（FrontEngine 数据库线程） | `pkg/db` |
| `OnlineMsg.pas` / `NoticeM.pas` | GM 广播与系统消息命令 |
| `AttackSabukWallConfig.pas` | 城堡攻城 GM 命令 |
| `ObjGuard.pas` / `ObjAxeMon.pas` | `AI_MODE_GUARD` 守卫 AI、飞斧远程攻击 |
| `BnkEngn.pas`（银行） | 源码为空框架且无独立协议，改由 NPC 脚本实现存取金币 |
| 婚姻 NPC 面对面交互 | 以 `MARRY <名字>` / `DIVORCE` 脚本命令提供同等能力 |
| `CM_CLICKEVENTICON` | 源码 `CmdUserCmd` → 功能脚本标签，现路由到 QFunction |

### 无法移植

| 源码单元 | 原因 |
| --- | --- |
| `PlugIn.pas` | 通过 `LoadLibrary` 加载 `M2Server.dll` 等 Pascal 编译插件的 Windows ABI；源码树内不含任何插件 DLL，Go 无法二进制兼容调用 |
| `g_ManageNPC` 会员系统 | `@Member`/`@Login` 属商业化会员功能，客户端无对应入口 |
| 部分 QFunction 标签 | `@ChangeItems`（物品交换）、`@AIStart`/`@AIStop`（个人机器人）、`@GotoDuelMap`（决斗地图）依赖尚未实现的子系统 |

## 物品使用系统 (2026-12-29)

- `CM_EAT` 完整实现 `ClientUseItems`：药水/食物/增益药、回城卷、随机传送石、地牢逃脱卷、
  祝福油、行会回城卷、修复油/超级修复油、修复神水、技能书、按次数物品、解包/宝箱、聚灵珠
- 新增真实换地图（`RM_CHANGEMAP` + `RM_SPACEMOVE_SHOW`），脚本 `MAPMOVE` 同步接入
- `envir/UnbindList.txt` 捆绑物品表、`IncHealth/IncSpell` 每秒恢复
- 死亡散落背包（`m2server.diescatterbagrate`，默认 3 → 1/3 概率），触发 `@ScatterBagItems`
- 配置新增 `homemap/homex/homey/redhomemap/redhomex/redhomey/useitemspeed/bundlesize/diescatterbagrate`

## QFunction 触发脚本 (2026-12-29)

- 启动加载 `envir/Market/QFunction-0.txt`（`@RELOADNPC` 可刷新）
- 触发点：装备/卸载、死亡、升级、杀人/杀怪、开箱、屠宰、丢弃、施法、聊天过滤、
  骑马、决斗胜负、组队、上下线、获得英雄
- 未定义标签自动忽略，避免误执行脚本开头

## 婚姻系统 (2026-12-29)

- 角色新增 `SpouseName`/`MarryCount`/`Divorced`（随角色快照持久化）
- 脚本命令 `MARRY <角色名>` / `DIVORCE`，校验未婚、异性、同地图
- 源码中该流程为 NPC 硬编码 + 面对面交互，现以脚本命令暴露同等能力

## 官方客户端联调修正 (2026-12-29)

按 `SelectClient.pas` / `ClMain.pas` 修正角色相关协议，官方客户端可直接登录：

| 消息 | 官方客户端格式 | 修正前 |
| --- | --- | --- |
| `CM_QUERYCHR (100)` | body = `账号/认证码` | 忽略 body（可用） |
| `CM_NEWCHR (101)` | body = `账号/角色名/发型/职业/性别` | 按 62 字节定长解析（错误） |
| `CM_SELCHR (103)` | body = `账号/角色名` | 按 30 字节定长解析（错误） |
| `CM_DELCHR (102)` | body = `角色名` | 按 30 字节定长解析（错误） |
| `SM_QUERYCHR (520)` | `Recog`=角色数、`Tag`=1、body=`[*]名字/职业/发型/等级/性别/` | 长度被写进 body 前 2 字节（错误） |

- 新增 `parseCharName` / `parseNewCharBody`，同时兼容旧的定长测试包
- RunGate：客户端消息早于 M2Server 连接建立时不再丢弃，改为入队并在 `GM_OPEN` 后按序转发
- 端到端验证：`loginsrv(15500)` + `logingate(7000)` + `rungate(7200)` + `m2server(16000)` 全链路
  `CM_QUERYCHR → SM_QUERYCHR`、`CM_NEWCHR → SM_NEWCHR_SUCCESS`、
  `CM_SELCHR → SM_STARTPLAY/SM_LOGON/SM_ABILITY/SM_SENDMYMAGIC/背包`、
  `CM_TURN → SM_TURN`、`CM_WALK → SM_WALK`、`CM_HIT → SM_HIT`

## 真实数据接入 (2026-12-29)

从 `mirserver\Mir200`（LOMCN 引擎）接入真实数据：

| 数据 | 来源 | 结果 |
| --- | --- | --- |
| 地图 | `Mir200\Map\*.map` | 746 个地图文件 |
| 物品 | `Envir\Database.mdb` → `StdItems` 表 | 908 条 |
| 技能 | `Database.mdb` → `Magic` 表 | 110 条 |
| 怪物 | `Database.mdb` → `Monster` 表 | 336 种 |
| 刷新点 | `Envir\MonGen.txt` | 4495 个 |
| 地图标记 | `Envir\MapInfo.txt` | 423 张地图 |
| 怪物掉落 | `Envir\MonItems\*.txt` | 272 个文件、7367 条掉落 |
| 其他配置 | `ItemBox/UnbindList/GroupItems/Robot/StartPoint/GuardList/MonSayMsg/MapQuest/MapMagicEvent/Merchant/Npcs/MiniMap` | 已复制到 `envir/` |
| NPC | `Envir\Npcs.txt` + `Envir\Merchant.txt` | 189 个 NPC（含商店/传送/管理员） |
| NPC 脚本 | `Envir\Npc_def`、`Envir\Market_def` | 18 + 280 个脚本 |
| 出生点 | `Envir\StartPoint.txt` | 7 张地图的出生点 |
| 守卫 | `Envir\GuardList.txt` | 51 个守卫 |
| 地图任务 | `Envir\MapQuest.txt` + `MapQuest_def` | 10 条任务规则 |
| 沙巴克 | `Castle\0\SabukW.txt` | 城堡地图 3、3 段城墙、4 守卫、12 弓箭手 |
| 管理/限制 | `AdminList.txt`、`DenyChrNameList.txt` | 3 个 GM 账号、保留角色名（本次为空） |
| 寄售白名单 | `AllowSellOffItem.txt` | 878 个允许寄售的物品 |
| 安全点 | `SafePoint.txt` | 各地图安全点 |
| 命令别名 | `Command.ini` | 7 个命令别名（如 `LetShout` → `AllowShout`） |
| 怪物喊话 | `Envir\MonSayMsg.txt` | 19 条（受击/死亡/击杀玩家/刷新） |
| 滚动公告 | `Notice\LineNotice.txt` | 4 条，按 `m2server.linenoticeinterval`（默认 300 秒）轮流发送 |
| 宝箱奖励 | `Envir\ItemBox.txt` | 已支持解析（宝箱名/物品名/类型/数量），按宝箱 Shape 归类 |
| 全局参数 | `!Setup.txt` | 地面物品消失时间 480000ms、喊话等级 20、怪物倍率 10、城堡税率 5 |

- 地图格式：52 字节 `TMapHeader` + 每格 12 字节 `TMapUnitInfo`（先 X 后 Y），与源码 `Envir.pas` 一致
- `StdItems`/`Magic`/`Monster` 表通过 ADO 导出为 UTF-8 CSV：`envir/StdItem.txt`、`envir/Magic.txt`、`envir/Monster.txt`
- 物品文本表支持 `Idx` 列（保留数据库索引）与 `ItemType` 推导（按 StdMode）
- 怪物文本表支持 `WALK_SPD/WalkStep/WalkWait/ATTACK_SPD/HIT` 等字段
- 启动时扫描 `maps/` 目录加载全部地图，并按大小写不敏感方式解析地图名

实测：启动加载 744 张地图、336 种怪物、4495 个刷新点、908 件物品、110 个技能，运行后生成 **7,700+ 怪物**，内存约 450 MB。

`maps/` 已加入 `.gitignore`（约 242 MB），需要真实地图时把原服务端 `Map` 目录链接过来：

```bat
mklink /J D:\code\mir2-go\maps "G:\...\Mir200\Map"
```

没有地图文件时，未加载的地图会退化为 1000×1000 默认地图，`MonGen.txt` 中该地图的刷新点会被跳过（不会撑爆内存）。

## 官方客户端文案编码修正 (2026-12-31)

按 `SendSocket(..., EncodeString(sMsg))` 与客户端 `DecodeString(sBody)` 对齐：

- `SM_SYSMESSAGE`、`SM_HEAR`/`SM_CRY`/`SM_WHISPER`/`SM_GROUPMESSAGE`/`SM_GUILDMESSAGE`、
  `SM_USERNAME`、`SM_DEALMENU`、`SM_SENDGUILDMEMBERLIST`、`SM_SENGRANKING`、
  `SM_QUERYUSERLEVELSORT`、`RM_CHANGEMAP` 的文本 body 改为 6bit 编码（`EncodeBuffer`）
- `SM_MERCHANTSAY` 按 `npcName/对话文本` 格式发送，`Recog` 为 NPC 编号，按钮以 `<文字/@标签>` 内嵌
- 取消把每个按钮单独发一条 `SM_MERCHANTSAY` 的做法

## 商店交互协议对齐 (2026-12-31)

- 解析 NPC 脚本 `[goods]` 段（`物品名 数量 时间`）到 `TNormNpc.GoodsList`（112 个脚本有该段）
- `SM_SENDGOODSLIST` 改为客户端格式：`Recog`=NPC 编号、`Param`=数量、body=`EncodeString(名称/分类/价格/库存/...)`
- `CM_USERBUYITEM`：按官方客户端 `body=EncodeString(物品名)`、`Param/Tag=索引` 解析，兼容旧二进制格式
- `CM_USERSELLITEM`：`Param/Tag` 组合为 MakeIndex，body 为物品名
- 点击 NPC 时记录 `sd.NPC`，供 `@buy` 列表使用

## 仓库/修理/回收协议对齐 (2026-12-31)

按客户端 `MakeDefaultMsg(ident, merchant, LoWord(index), HiWord(index), 0) + EncodeString(name)` 统一：

- `CM_USERSTORAGEITEM` / `CM_USERTAKEBACKSTORAGEITEM`：`Param|Tag<<16` 组成 MakeIndex
- `CM_USERREPAIRITEM` / `CM_MERCHANTQUERYREPAIRCOST`：`Param|Tag<<16` 组成 MakeIndex（原为 `Tag|Series`）
- `CM_MERCHANTQUERYSELLPRICE`：`Param|Tag<<16` 定位物品 + 解码 body 名称，`SM_SENDBUYPRICE` 的 `Recog` 返回价格
- `decodeClientText`：按 6bit 特征判断并解码 `EncodeString` 文本，兼容明文测试数据

## 客户端协议全面对齐 (2026-12-31)

对照 `HeroMirClient` 实际收发格式修正 RunGate 与 M2Server 的 body 编解码，并按客户端字段位置对齐消息头：

- RunGate 改为只编解码 16 字符消息头，body 原样透传：客户端→服务端由 M2Server 按需 `DecodeBuffer`；服务端→客户端只编码头，body 由 M2Server 预先编码一次
- 客户端文本 body 统一严格 `DecodeBuffer` 解码（此前按 6bit 特征猜解决会误伤纯 ASCII 名称）
- 入站字段修正：`CM_CLICKNPC`(Recog=NPC/Series=大框关闭)、`CM_QUERYUSERNAME`、`CM_DEAL*`/`CM_DUEL*`、`CM_DROPGOLD`、`CM_MAGICKEYCHANGE`、`CM_HEROMAGICKEYCHANGE`、`CM_HEROTARGET`/`CM_HEROGROUPATTACK`、`CM_OPENITEMBOX`、`CM_REPAIRFIRDRAGON`、`CM_SENDSELLOFF*`/`CM_SENDCHANGEITEM`、`CM_STARTSTORE`/`CM_QUERYSTORE`/`CM_BUYSTOREITEM`、`CM_BUYSHOPITEM` 等
- 交易/决斗目标解析支持客户端空 body：按角色朝向取面前玩家（`resolvePosePlayer`）
- 新增 `CM_SENDCHANGEITEM` 处理器并补齐 `SM_SENDCHANGEITEM*`/`SM_SENDUPGRADEITEM*`/`SM_MAKEDRUG_*` 常量
- 组/行会/行会结盟/创建组队等文本体改为解码后使用，组队创建要求目标玩家存在
- 出站修正：`SM_QUERYCHR`、`SM_ABILITY`(Recog=金币/Param=职业/Tag=Series=元宝，body=EncodeBuffer(TAbility))、`SM_SUBABILITY`(仅头字段)、`SM_HEALTHSPELLCHANGED`、`SM_GOLDCHANGED`、`SM_WEIGHTCHANGED`、`SM_DURACHANGE`、`SM_SENDUSEITEMS`、`SM_BAGITEMS`/`SM_HEROBAGITEMS`/`SM_SENDMYMAGIC` 的 `/` 分隔编码项、`SM_ITEMSHOW`/`SM_ITEMHIDE`（Recog=掉落ID/Series=Looks/body=名称）、`SM_ADDITEM`/`SM_DELITEM`（单个编码 `TClientItem`）、`SM_HEROABILITY`、`SM_HEROLOGON`（EncodeBuffer(TMessageBodyWL)）、移动/受击/死亡 CharDesc body 编码、`SM_GROUPMESSAGE`/`SM_GUILDMESSAGE`/`SM_DUELMENU`、`SM_BUYITEM_SUCCESS`（Recog=金币、Param/Tag=商品索引）、`SM_USERSELLITEM_OK`（Recog=金币）、`SM_SENDSELLOFFGOODSLIST` 头字段与双层编码等
- `ItemManager.AddItem` 同步掉落物与 `TUserItem.MakeIndex`，修复拾取与显示不一致
- 交易金币响应字段与客户端 `Recog`/`Param`/`Tag` 语义对齐

## 官方客户端登录链路补全 (2026-12-31)

对照 `HeroMirClient` 的登录/选区状态机补全 Go 登录四进程：

- **LoginGate**：修复 `$` 分帧解析（此前粘包会丢弃后续帧），支持 `%idx/#...!$` 转发；保留 `%` 与 `#` 两种帧格式
- **LoginSrv**：按官方协议实现
  - `CM_QUERYSERVERNAME(107)` → `SM_SERVERNAME(537)`，`Series`=服务器数量，body=`EncodeString(名称/状态/...)`
  - `CM_SELECTSERVER(104)` → `SM_SELECTSERVER_OK(530)`，body=`EncodeString(SelGateIP/端口/会话ID)`
  - `CM_IDPASSWORD(2001)` → 校验账号并发送 `SM_PASSOK_SELECTSERVER(529)`，body=`EncodeString(SelGateIP/端口/会话ID)`；失败发送 `SM_PASSWD_FAIL(503)`
  - 内存数据库下首次登录自动创建账号，便于无预置账号环境直接登录
- **SelGate**（`cmd/selserver`）：从占位实现改为真实桥接
  - 解析客户端 `#code + EncodeMessage + EncodeString` 帧，去掉客户端 code 后转发给 M2Server
  - 将 M2Server 响应还原为官方客户端格式 `# + 16 字符头 + body + !`
  - 支持 `CM_QUERYCHR/NEWCHR/DELCHR/SELCHR`，忽略未启用的随机码消息
- **RunGate**：
  - 检测首包 RunLogin（`**账号/角色/...`），作为 GM_DATA 转发给 M2Server 认证
  - 服务端→客户端只编码 12 字节消息头，去掉错误的 `#1` 前缀（官方客户端从 `#` 后直接读取 16 字符头）
  - 客户端 code 位不再强制要求为 1，允许 1~9 循环
- **M2Server**：
  - `CM_QUERYCHR/NEWCHR/DELCHR` 从 body 解析账号（支持 SelGate 桥接与内存库自动建号）；角色列表为空时也发送 `SM_QUERYCHR`
  - `CM_SELCHR` 改为发送 `SM_STARTPLAY`（body=`EncodeString(RunGateIP/端口)`），不再直接登录
  - 新增 RunLogin 处理：解析账号/角色/校验位并调用统一 `startPlayerSession` 发送完整登录序列（`SM_NEWMAP`、`SM_SERVERCONFIG`、`SM_LOGON`、`SM_FEATURECHANGED`、属性、技能、地图信息、背包、装备、血蓝、负重、场景对象）
  - 角色登录后完整属性/装备/技能/背包/地图数据同步顺序与客户端 `HeroMirClient` 对齐

验证：启动 `loginsrv / logingate / selserver / rungate / m2server` 五进程，使用模拟官方客户端协议完成 `CM_QUERYSERVERNAME → CM_SELECTSERVER → CM_IDPASSWORD → CM_QUERYCHR → CM_NEWCHR → CM_SELCHR → RunLogin → SM_NEWMAP/SM_LOGON/SM_ABILITY` 全流程。

## 移动/攻击/施法与细节协议对齐 (2026-12-31)

按 `HeroMirClient` 的 `SendActMsg` / `SendSpellMsg` 实际封包修正：

- **移动/攻击/食物的坐标编码**：官方客户端 `CM_TURN/CM_WALK/CM_RUN/CM_SITDOWN/CM_HORSERUN/CM_HIT/CM_*HIT` 使用 `Recog=MakeLong(X,Y)`、`Tag=dir`；现在统一从 `Recog` 解出 X/Y、从 `Tag` 解出方向，移速方向与广播头字段同步修正
- **客户端 Chat/动作 body**：服务端→客户端移动/转身/奔跑广播附带编码后的 `TCharDesc`，攻击/坐下半身不带多余 body
- **施法封包**：`CM_SPELL` 的 `Tag` 为魔法 ID、`Recog=MakeLong(目标X,目标Y)`、`Param/Series` 为目标 actor id；按目标 actor 优先定位坐标
- **攻城 Doors**：`CM_OPENDOOR` 使用 `Param=X/Tag=Y`
- **屠宰**：`CM_BUTCH` 使用 `Recog=怪物ID`、`Param=X`、`Tag=Y`、`Series=方向`
- **商品详情**：`SM_SENDDETAILGOODSLIST` 改为 `Recog=NPC`、`Param=数量`、`Tag=起始行`，body=`EncodeString(编码Item + '/')`
- **用户状态**：`SM_SENDUSERSTATE` body 使用 `EncodeBuffer`
- **宝箱**：`SM_OPENITEMBOX_FAIL` 的 `Recog` 为错误码；`SM_GETSELBOXITEMNUM` 的 `Recog` 为格子索引
- **新增动作协议回归测试**：`action_protocol_test.go` 验证 `Recog=XY + Tag=dir` 的行走/转身/攻击解析与广播

## 实机联调与稳定性修复 (2026-12-31)

新增 `cmd/e2e_probe`：按官方客户端封包格式走完整五进程链路，并覆盖登录后玩法：

- **登录链**：`LoginGate → LoginSrv → SelGate → RunGate → M2Server`，角色查询/创建/选择、RunLogin、登录序列、重连持久化
- **动作**：`CM_WALK/CM_RUN/CM_TURN/CM_HIT/CM_SITDOWN/CM_QUERYUSERNAME`
- **聊天**：`CM_SAY` body 统一 `EncodeString` 解码，普通聊天与 `@make` 等测试命令恢复正常
- **商店/仓库**：真实 NPC（Noah `4Tdu`）对话、`@sell/@buy/@storage/@getback/@repair` 标签在脚本执行后继续触发对应窗口；商品列表、购买、出售、仓库存取
- **仓库持久化**：仓库以角色 `CharID` 为键（修复所有角色共用 `ID=0` 的问题），登录快照保存/恢复仓库物品与金币
- **装备/掉落/拾取**：穿脱、掉落、拾取均走真实客户端封包
- **删除角色**：`CM_QUERYDELCHR/CM_RESTORECHR` + `SM_FINDDELCHR*`，角色软删除与恢复（内存/MySQL/SQLite）
- **网关稳定性**：LoginGate/LoginSrv 不再因 30 秒空闲断开，LoginGate 与 LoginSrv 连接可自动重连；GateSession 每次写包前重置写超时（修复登录/游戏 30 秒后连接被关闭）
- **安全性**：`GetActorByID` 不再把 nil 怪物包装成非 nil 接口，修复怪物 AI 空指针崩溃

## 账号/技能/升级与多客户端联调 (2026-12-31)

- **账号管理**：`LoginSrv` 新增 `CM_ADDNEWUSER/CM_CHANGEPASSWORD/CM_UPDATEUSER` 与 `SM_NEWID_*`/`SM_CHGPASSWD_*`/`SM_UPDATEID_*`，按官方 `TUserEntry`（174 字节短字符串布局）解析
- **角色创建**：最多 5 个角色，名称长度 ≤14 字节，校验职业/性别范围，拒绝敏感名与重名
- **软删除角色**：`CM_QUERYDELCHR` → `SM_FINDDELCHR`（21 字节 `TDisabledChar`），`CM_RESTORECHR` → 恢复后 `SM_QUERYCHR`；内存/MySQL/SQLite 统一支持
- **技能**：技能书（StdMode 4）学习 `SM_ADDMAGIC`，`CM_SPELL` 施法广播 `SM_SPELL`；e2e 已验证战士学到凌越剑法并施法
- **物品升级**：`CM_SENDUPGRADEITEM` 按源码 55/56 材料规则处理成功、降级、销毁，读取 `!Setup.txt` 的 `ItemMaxStarCount`
- **寄售详情**：`CM_SENDQUERYSELLOFFITEM` 返回 `SM_SENDSELLOFFGOODSLIST`（20008）与 `TClientSellItem`
- **在线玩家索引修复**：M2Server 改用 `actor.GetPlayerManager()`，修复 `actor.FindPlayerByName` 查不到在线玩家导致交易/组队/决斗/召唤全部失败的问题
- **GM 权限**：命令只校验最低权限，管理员（10）可正常使用 `@Move/@PositionMove/@Recall` 等
- **多客户端 e2e**：交易（菜单/加物品/双方确认/到账）、组队（创建/移除）、决斗（菜单/取消）通过真实双连接验证

## 地图连接点/战斗/寄售联调 (2026-12-31)

- **地图连接点**：解析 `MapInfo.txt` 中 `源图 x,y -> 目标图 x,y` 路线，`CM_WALK/CM_RUN/CM_HORSERUN` 踩到连接点时发送 `SM_CHANGEMAP` 并切换地图、刷新视野
- **玩家视野**：登录/换图时向附近玩家广播外观，`sendMapObjects` 补发同图其他玩家；修复玩家互相不可见
- **战斗 e2e**：GM 生成怪物现在注册到怪物管理器并广播外观，`CM_HIT` 击杀后广播 `SM_DEATH`
- **组队同步**：创建/加入/移除成员时向全组广播 `SM_GROUPMEMBERS`
- **地图门**：`CM_OPENDOOR` 按门索引打开同一组门格，向周围广播 `SM_OPENDOOR_OK`，开门后方可通过；门 8 秒后自动关闭并广播 `SM_CLOSEDOOR`；新进入视野的玩家同步当前开门状态
- **行会面板**：`SM_OPENGUILDDLG` body 补全公会名/指挥模式/公告/敌对/盟友，客户端可完整显示
- **关闭保存**：M2Server 收到退出信号时保存全部在线玩家，避免异常停服丢失背包/仓库/任务数据
- **角色外观**：`TCharDesc.AddStatus` 现在携带职业、沙巴克徽记、摆摊状态，客户端可正确显示其他玩家职业与摊位标记
- **名称同步**：地图对象出现/换图/登录时同步 `SM_USERNAME`，玩家、NPC、怪物名称正确显示
- **攻城 NPC**：沙巴克总管对话使用真实城堡名，不再硬编码
- **寄售 e2e**：上架、双方列表、跨角色购买、买家背包到账均通过真实双连接验证
- **GM `@Mob`**：改用真实怪物模板并生成到角色正面格子，便于测试与 GM 使用

## 行会创建/持久化 (2026-12-31)

- **行会创建**：商人对话框选择 `@@buildguildnow\r行会名`，校验金币（`!Setup.txt BuildGuild`，默认 1,000,000）、名称长度、重名，创建后发送 `SM_BUILDGUILD_OK`、`SM_CHANGEGUILDNAME` 并扣除金币
- **行会成员**：`CM_GUILDADDMEMBER` 加入后成员可打开行会面板
- **行会持久化**：启动时从数据库加载行会与成员，创建/解散/成员变更后保存；`saveAllGuilds` 在关闭时执行
- **GM `@AddGold`**：增加金币并同步 `SM_GOLDCHANGED`，用于行会创建等测试
- 真实 NPC 数据存在时不再叠加内置默认商人，避免默认中文商品名与真实 ASCII 物品表不匹配导致无法购买
- e2e 验证创建、名称同步、面板打开、成员加入
- e2e 追加攻城登记（SabukWall）、强制开始/停止攻城战、双行会结盟
- GM `@CHANGESABUKLORD <城堡> <公会>` 变更沙巴克所有者，并向成员同步 `SM_USERCASTLE` 徽记

## 英雄系统补全 (2026-12-31)

- **脚本命令**：`CREATEHERO`/`GIVEHERO` 创建英雄、`DELETEHERO`/`CLEARHERO` 删除，`HAVEHERO` 与 `HERO.CHECKONLINE` 条件；真实 `Hero-3.txt` 脚本的创建流程可执行
- **登录/登出**：`CM_HEROLOGON` 只登录已存在的英雄记录（不再免费自动创建），`CM_HEROLOGOUT` 隐藏英雄但保留记录
- **持久化**：英雄名称、职业、性别、等级、经验、血量/魔法、位置、背包、装备、魔法列表纳入角色快照；断线时英雄转为离线记录
- **e2e**：英雄脚本创建、上线、下线、再次上线复用记录

## NPC 脚本引擎补全 (2026-12-31)

- **条件缺省比较符**：`CHECKGOLD/CHECKLEVEL/CHECKGAMEPOINT/CHECKPKPOINT/CHECKBANK <值>` 按 `>=` 解析（原实现要求显式操作符，真实脚本大量使用缺省形式）
- **`#ELSESAY`**：解析为 ELSE+SAY 分支，条件不成立时正确显示 else 对话
- **`HERO.` 前缀**：`HERO.ADDSKILL`/`HERO.GIVE`/`HERO.CHANGELEVEL`/`HERO.HUMANHP`/`HERO.HUMANMP`/`HERO.CHECKJOB`，真实 `Hero-3.txt` 可完整执行
- **新增动作**：`SENDCOLORMSG`、`CHANGEJOB`、`EXCHANGEMAP`、`GOHOME`、`ADDBATCH`/`BATCHMOVE`/`BATCHDELAY`、`HEROLOGOUT`
- **新增条件**：`DAYTIME`、`DAYOFWEEK`、`ISADMIN`
- **仓库脚本**：`SAVEGOLD`/`GETGOLD`/`VIEWGOLD`/`CHECKBANK` 改用角色 `CharID`
- 新增脚本回归测试覆盖上述分支

## 视野同步 / 决斗地图 / 物品升级脚本 (2027-01-02)

- **视野同步**：登录/换图/传送时重置视野对象；行走、奔跑时按 12 格视野增量发送 `SM_TURN`/`SM_USERNAME` 与 `SM_DISAPPEAR`；地面物品按视野同步 `SM_ITEMSHOW`/`SM_ITEMHIDE`；开启的门随视野同步 `SM_OPENDOOR_OK`/`SM_CLOSEDOOR`
- **传送修复**：`spaceMovePlayer` 改发 `SM_CHANGEMAP`（不再误发内部 `RM_CHANGEMAP`），并广播旧图消失、新图外观与名称，同步新图对象和血量
- **决斗地图**：支持 `MapInfo` 的 `DUEL` 地图预约/释放；双方确认前校验空闲地图，无可用地图时按源码提示并取消；确认后触发 `@GotoDuelMap`
- **决斗脚本命令**：条件/动作 `GETDUELMAP`、动作 `CLEARDUELMAP`（释放地图并传送回城）、`GETDUELITEMS`（胜者领取押金与赌注物品，背包满掉地）
- **决斗结算**：死亡时先标记 `Defeat` 再触发 `@Victory`/`@Defeat`；脚本未领取奖励时自动结算，避免重复或顺序错误
- **物品升级脚本**：支持 `CHANGEITEMNEWADDVALUE`、`CHANGEITEMS`、`MOV`/`MOVR`/`INC`/`DEC`、`<$STR(S01)>` 变量替换；`CM_SENDCHANGEITEM` 记录选中物品，动作完成后通过 `SM_SENDCHANGEITEM_OK` 返回更新后的 `TClientItem`
- 新增视野同步、决斗地图与脚本命令回归测试

## 动作应答与技能特效修复 (2027-01-02)

- **动作应答**：移动/转身/攻击/技能/骑马等动作后回发 `+GOOD/<tick>`，失败回发 `+FAIL/<tick>`；RunGate 支持原始文本帧转发，客户端 `ActionLock` 可正常释放，修复动作后长时间无法继续移动/施法
- **移动失败**：`SM_MOVEFAIL` 补齐当前坐标、方向与 `TCharDesc` body，并发送 `+FAIL` 释放客户端预移动状态
- **技能特效**：`SM_SPELL` 仅广播给其他玩家，`Series` 改为技能 `Effect`；新增 `SM_MAGICFIRE`（目标坐标、EffectType/Effect、目标 Recog）与 `SM_MAGICFIRE_FAIL`，客户端施法动画不再等待超时，特效可正常触发
- **技能表加载**：修复 `Magic.txt` 数值 `EffectType` 被折叠为 0 的问题（保留 0..10 原始类型）；技能名与描述按 Pascal 短字符串打包，客户端技能列表与 EffectType=0 判断恢复正常
- **战士技能**：支持刺杀/半月/烈火/双龙斩/野蛮冲撞等开启切换与原始状态指令（`+LNG`/`+WID`/`+CRS`/`+FIR`/`+TWN`），补齐 `SM_*HIT` 广播映射
- e2e 动作/技能检查同步更新（`CM_SPELL` 验证 `SM_MAGICFIRE`）

## NPC 脚本扩展与定时传送 (2027-01-02)

- **新增条件**：`EQUAL`、`LARGE`、`SMALL`、`GENDER`、`HOUR`、`MIN`、`UNIT`、`ISTAKEITEM`、`CHECKGROUPJOBBALANCE`，并支持 `#IF` 多条件行与内联条件正确分段
- **脚本变量**：`PARAM1/PARAM2/PARAM3` 上下文参数，供 `MONGEN` 指定地图与坐标范围
- **新增动作**：`RESET` 批量清任务标记、`MONGEN` 按模板刷怪、`MONCLEAR` 清空地图怪物、`MAP` 随机传送、`TAKEW` 扣除穿戴装备、`PLAYDICE` 发送骰子界面并等待客户端回调、`GMEXECUTE` 以 GM 权限执行命令、`TAKECHECKITEM` 删除最近检查的物品
- **定时传送**：`TIMERECALL`/`BREAKTIMERECALL` 记录当前位置与到期时间，到期自动传送回记录点
- **召回地图**：`RECALLMAP` 将指定地图玩家召回 NPC 所在地图
- **GM 命令**：新增 `@Realive [玩家]`，可复活指定玩家并同步血量
- 新增 `pkg/script/script_extra_test.go` 覆盖新增条件/动作与传送

## 怪物移动与显示修复 (2027-01-02)

- **怪物外观**：读取 `Monster.txt` 的 `RaceImg` 列，`GetFeature` 低字节改为 `RaceImg`（原误用 AI `Race`），高字为 `Appr`；怪物不再使用错误的动作族/精灵帧
- **NPC 外观**：NPC `GetFeature` 低字节改为 `RCC_MERCHANT`（`RC_ANIMAL=50`），高字为 `Appr`，客户端使用 NPC 专用渲染
- **角色外观**：玩家与英雄 `GetFeature` 按源码 `MakeHumanFeature(0, dress, weapon, hair)` 组合（含装备 `Shape*2`、性别、头盔发型），修正衣服/武器/发型显示
- **怪物移动**：
  - 怪物单步移动改用 `SM_WALK`（客户端怪物基类 `CalcActorFrame` 不支持 `SM_RUN`，避免动作卡死/位移错位）
  - 广播范围改为 12 格（原误用怪物 AI 视野 6 格，7~12 格玩家看不到移动）
  - 实现 `WalkSpeed` 移动间隔与 `WalkStep`/`WalkWait` 停步等待，追踪时遇障尝试相邻方向
  - 攻击 `SM_HIT` 参数改为怪物自身坐标（原误传目标坐标导致客户端瞬移）
- **英雄移动**：同步改为单步 `SM_WALK` 与自身攻击坐标
- 新增 `pkg/game/actor/monster_display_test.go`、`pkg/game/npc/npc_test.go` 回归测试

## 复活黑屏与守卫 AI 修复 (2027-01-02)

- **复活黑屏**：`respawnDeadPlayers` 之前发送无地图名 body 的 `SM_NEWMAP`，客户端 `Map.LoadMap("")` 导致黑屏；现在补齐 `SM_NEWMAP` 的坐标与地图名 body，并补发地图信息与视野对象
- **守卫 AI**：`Monster.txt` 中 `Race=11`（Guard）与 `Race=112`（ArcherGuard）的模板（含 MonGen 刷出的 ArcherGuard）自动使用 `AI_MODE_GUARD`，只攻击 PK 玩家，不再秒杀出生点新手；守卫不再随机游走
- **攻击距离**：`Distance` 改为 Chebyshev 距离（与源码 `GetAttackDir` 的 8 方向相邻判定一致），怪物/英雄斜向相邻即可攻击，不再踩到玩家所在格子
- 新增 `cmd/m2server/respawn_test.go` 与守卫 AI/斜向攻击回归测试

## 小地图协议修复 (2027-01-02)

- `loadMiniMaps` 解析 `envir/MiniMap.txt` 的 `地图名 编号` 映射（如 `0 → 101`），替换原仅统计行数的占位实现
- `handleWantMiniMap` 按玩家当前地图查找编号，存在时返回 `SM_READMINIMAP_OK` 且 `Param=编号`，未配置地图才返回 `SM_READMINIMAP_FAIL`
- 修复客户端按 `V`/切换地图后提示 `No MiniMap Available.` 且不显示小地图的问题
- 新增 `TestLoadMiniMapsFrom`、`TestHandleWantMiniMap`、`TestHandleWantMiniMapUnknownMapFails` 回归测试

## 许可证

MIT License - 详见 [LICENSE](LICENSE) 文件

---

**注意**: 本项目仅供学习研究使用，请勿用于商业目的。