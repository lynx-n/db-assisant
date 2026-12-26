package utils

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

const (
	// 起始时间戳 (2023-01-01 00:00:00 UTC)
	snowflakeEpoch int64 = 1672531200000

	// 机器ID所占位数 (减小位数)
	workerIDBits int64 = 5

	// 序列号所占位数 (减小位数)
	sequenceBits int64 = 7

	// 时间戳位数 (控制总位数在15位以内)
	timestampBits int64 = 37

	// 机器ID最大值 (31)
	maxWorkerID int64 = -1 ^ (-1 << workerIDBits)

	// 序列号最大值 (127)
	maxSequence int64 = -1 ^ (-1 << sequenceBits)

	// 时间戳左移位数
	timestampLeftShift int64 = sequenceBits + workerIDBits

	// 机器ID左移位数
	workerIDLeftShift int64 = sequenceBits

	// 最大可表示的时间戳 (防止溢出)
	maxTimestamp int64 = -1 ^ (-1 << timestampBits)
)

// Snowflake 雪花算法结构体
type Snowflake struct {
	mu        sync.Mutex
	timestamp int64
	workerID  int64
	sequence  int64
}

// 全局雪花算法实例
var (
	snowflake     *Snowflake
	snowflakeOnce sync.Once
)

// NewSnowflake 创建一个新的雪花算法实例
func NewSnowflake(workerID int64) (*Snowflake, error) {
	if workerID < 0 || workerID > maxWorkerID {
		return nil, errors.New("worker ID超出范围")
	}

	return &Snowflake{
		timestamp: 0,
		workerID:  workerID,
		sequence:  0,
	}, nil
}

// NextID 生成下一个唯一ID
func (s *Snowflake) NextID() (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 获取当前时间戳（毫秒）
	now := time.Now().UnixNano() / 1e6

	// 如果当前时间小于上一次生成ID的时间，说明系统时钟回退，返回错误
	if now < s.timestamp {
		return 0, errors.New("系统时钟回退，拒绝生成ID")
	}

	// 计算相对时间戳
	deltaTime := now - snowflakeEpoch

	// 检查时间戳是否超出范围
	if deltaTime > maxTimestamp {
		return 0, errors.New("时间戳超出范围，无法生成ID")
	}

	// 如果是同一时间生成的，则进行序列号递增
	if now == s.timestamp {
		s.sequence = (s.sequence + 1) & maxSequence
		// 序列号溢出，等待下一毫秒
		if s.sequence == 0 {
			// 阻塞到下一个毫秒
			for now <= s.timestamp {
				now = time.Now().UnixNano() / 1e6
			}
			deltaTime = now - snowflakeEpoch
		}
	} else {
		// 不同毫秒内，序列号重置为0
		s.sequence = 0
	}

	// 更新上次生成ID的时间戳
	s.timestamp = now

	// 生成并返回唯一ID
	id := (deltaTime << timestampLeftShift) |
		(s.workerID << workerIDLeftShift) |
		s.sequence

	// 确保ID在15位以内
	if id < 0 || len(fmt.Sprint(id)) > 15 {
		return 0, errors.New("生成ID超出15位范围")
	}

	return id, nil
}

// InitSnowflake 初始化全局雪花算法实例
func InitSnowflake(workerID int64) error {
	var err error
	snowflakeOnce.Do(func() {
		snowflake, err = NewSnowflake(workerID)
	})
	return err
}

// ensureSnowflake 保证未显式 Init 时也有可用实例，避免业务代码直接 panic。
func ensureSnowflake() {
	snowflakeOnce.Do(func() {
		snowflake, _ = NewSnowflake(1)
	})
}

// GetUID 获取全局唯一ID
func GetUID() (int64, error) {
	ensureSnowflake()
	return snowflake.NextID()
}

// MustGetUID 获取全局唯一ID，如果出错则panic
func MustGetUID() int64 {
	id, err := GetUID()
	if err != nil {
		panic(err)
	}
	return id
}

// GetUIDString 获取全局唯一ID的字符串表示形式
func GetUIDString() (string, error) {
	id, err := GetUID()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%015d", id), nil
}

// MustGetUIDString 获取全局唯一ID的字符串表示形式，如果出错则panic
func MustGetUIDString() string {
	id, err := GetUIDString()
	if err != nil {
		panic(err)
	}
	return id
}
