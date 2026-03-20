#!/bin/bash

# 启动所有服务

echo "启动 review-service..."
nohup /Users/yujia/Desktop/rs/review-system-complete/services/review-service/review-service > /tmp/review-service.log 2>&1 &
disown
sleep 5

echo "启动 review-b..."
nohup /Users/yujia/Desktop/rs/review-system-complete/services/review-b/review-b > /tmp/review-b.log 2>&1 &
disown
sleep 2

echo "启动 review-c..."
nohup /Users/yujia/Desktop/rs/review-system-complete/services/review-c/review-c > /tmp/review-c.log 2>&1 &
disown
sleep 2

echo "启动 review-o..."
nohup /Users/yujia/Desktop/rs/review-system-complete/services/review-o/review-o > /tmp/review-o.log 2>&1 &
disown
sleep 2

echo "启动 review-job..."
nohup /Users/yujia/Desktop/rs/review-system-complete/services/review-job/review-job > /tmp/review-job.log 2>&1 &
disown
sleep 2

echo "所有服务已启动"
echo "等待服务初始化..."
sleep 5
echo "检查 Consul 注册:"
curl -s http://127.0.0.1:8500/v1/catalog/service/review.service | grep -o '"ServiceName":"[^"]*"' | head -1
echo ""
echo "测试服务:"
curl -s http://127.0.0.1:8482/v1/review/1 && echo ""
curl -s http://127.0.0.1:8483/v1/review/1 && echo ""
curl -s http://127.0.0.1:8484/v1/review/1 && echo ""
curl -s http://127.0.0.1:8485/o/v1/review/1 && echo ""
