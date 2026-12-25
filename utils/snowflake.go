package utils

import (
	"errors"
	"strconv"
	"sync"
	"time"
)

var (
	// Epoch 雪花 ID 起始时间（毫秒）。
	Epoch int64 = 1577836800000

	// NodeBits 机器位，StepBits 序列位；两者之和默认 22（与 41 位时间戳共 63 位）。
	NodeBits uint8 = 12
	StepBits uint8 = 10

	mu        sync.Mutex
	nodeMax   int64 = -1 ^ (-1 << NodeBits)
	nodeMask        = nodeMax << StepBits
	stepMask  int64 = -1 ^ (-1 << StepBits)
	timeShift       = NodeBits + StepBits
	nodeShift       = StepBits
)

type Snowflake struct {
	mu    sync.Mutex
	epoch time.Time
	time  int64
	node  int64
	step  int64

	nodeMax   int64
	nodeMask  int64
	stepMask  int64
	timeShift uint8
	nodeShift uint8
}

type ID uint64

// NewSnowflake 创建指定节点号的雪花 ID 生成器。
func NewSnowflake(node int64) (*Snowflake, error) {
	mu.Lock()
	nodeMax = -1 ^ (-1 << NodeBits)
	nodeMask = nodeMax << StepBits
	stepMask = -1 ^ (-1 << StepBits)
	timeShift = NodeBits + StepBits
	nodeShift = StepBits
	mu.Unlock()

	if int(NodeBits)+int(StepBits) > 22 {
		return nil, errors.New("Snowflake NodeBits + StepBits must be <= 22")
	}

	n := Snowflake{
		node:      node,
		nodeMax:   nodeMax,
		nodeMask:  nodeMask,
		stepMask:  stepMask,
		timeShift: timeShift,
		nodeShift: nodeShift,
	}
	if n.node < 0 || n.node > n.nodeMax {
		return nil, errors.New("Snowflake number must be between 0 and " + strconv.FormatInt(n.nodeMax, 10))
	}

	var curTime = time.Now()
	n.epoch = curTime.Add(time.Unix(Epoch/1000, (Epoch%1000)*1000000).Sub(curTime))

	return &n, nil
}

// Generate 生成唯一雪花 ID。
func (n *Snowflake) Generate() ID {
	n.mu.Lock()
	defer n.mu.Unlock()

	now := time.Since(n.epoch).Nanoseconds() / 1000000
	if now < 0 {
		now = 0
	}

	if now == n.time {
		n.step = (n.step + 1) & n.stepMask
		if n.step == 0 {
			for now <= n.time {
				now = time.Since(n.epoch).Nanoseconds() / 1000000
			}
		}
	} else {
		n.step = 0
	}
	n.time = now

	return ID((now)<<n.timeShift | (n.node << n.nodeShift) | (n.step))
}

func (f ID) Uint64() uint64 { return uint64(f) }

func ParseInt64(id int64) ID   { return ID(id) }
func ParseUint64(id uint64) ID { return ID(id) }

func ParseString(id string) (ID, error) {
	i, err := strconv.ParseUint(id, 10, 64)
	return ID(i), err
}

func ParseBase2(id string) (ID, error) {
	i, err := strconv.ParseUint(id, 2, 64)
	return ID(i), err
}

func (f ID) String() string { return strconv.FormatUint(uint64(f), 10) }
func (f ID) Base2() string  { return strconv.FormatUint(uint64(f), 2) }

// TimeUnix 返回雪花 ID 的毫秒时间戳。
func (f ID) TimeUnix() int64 {
	mu.Lock()
	shift := timeShift
	mu.Unlock()
	return (int64(f) >> shift) + Epoch
}

func (f ID) TimeSecond() time.Time {
	return time.Unix(f.TimeUnix()/1000, 0)
}

func (f ID) Time() time.Time {
	return time.Unix(0, f.TimeUnix()*1000000)
}

// Node 返回雪花 ID 的节点号（按当前全局 NodeBits/StepBits 解析）。
func (f ID) Node() int64 {
	mu.Lock()
	mask, shift := nodeMask, nodeShift
	mu.Unlock()
	return (int64(f) & mask) >> shift
}

// Step 返回雪花 ID 的序列号（按当前全局 StepBits 解析）。
func (f ID) Step() int64 {
	mu.Lock()
	mask := stepMask
	mu.Unlock()
	return int64(f) & mask
}
