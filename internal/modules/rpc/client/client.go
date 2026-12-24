package client

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"sync"
	"time"

	"google.golang.org/grpc/status"

	"github.com/ouqiang/gocron/internal/modules/logger"
	"github.com/ouqiang/gocron/internal/modules/rpc/grpcpool"
	pb "github.com/ouqiang/gocron/internal/modules/rpc/proto"
	"golang.org/x/net/context"
	"google.golang.org/grpc/codes"
)

var (
	taskMap sync.Map
)

var (
	errUnavailable = errors.New("无法连接远程服务器")
)

func generateTaskUniqueKey(ip string, port int, id int64) string {
	return fmt.Sprintf("%s:%d:%d", ip, port, id)
}

func Stop(ip string, port int, id int64) {
	key := generateTaskUniqueKey(ip, port, id)
	value, ok := taskMap.Load(key)
	if !ok {
		return
	}
	if cancel, ok := value.(context.CancelFunc); ok {
		cancel()
	}
}

func Exec(ip string, port int, taskReq *pb.TaskRequest) (output string, err error) {
	defer func() {
		if r := recover(); r != nil {
			logger.Errorf("panic#rpc/client.go:Exec#%v", r)
			output = ""
			err = fmt.Errorf("执行任务异常: %v", r)
		}
	}()
	if taskReq == nil {
		return "", errors.New("任务请求为空")
	}
	addr := net.JoinHostPort(ip, strconv.Itoa(port))
	c, err := grpcpool.Pool.Get(addr)
	if err != nil {
		return "", err
	}
	// 不修改调用方传入的请求对象, 避免多个主机并发调用时产生数据竞争
	timeout := taskReq.Timeout
	if timeout <= 0 || timeout > 86400 {
		timeout = 86400
	}
	req := &pb.TaskRequest{
		Id:      taskReq.Id,
		Command: taskReq.Command,
		Timeout: timeout,
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
	defer cancel()

	taskUniqueKey := generateTaskUniqueKey(ip, port, req.Id)
	taskMap.Store(taskUniqueKey, cancel)
	defer taskMap.Delete(taskUniqueKey)

	resp, err := c.Run(ctx, req)
	if err != nil {
		return parseGRPCError(err)
	}

	if resp.Error == "" {
		return resp.Output, nil
	}

	return resp.Output, errors.New(resp.Error)
}

func parseGRPCError(err error) (string, error) {
	switch status.Code(err) {
	case codes.Unavailable:
		return "", errUnavailable
	case codes.DeadlineExceeded:
		return "", errors.New("执行超时, 强制结束")
	case codes.Canceled:
		return "", errors.New("手动停止")
	}
	return "", err
}
