package job

import (
	"fmt"
	"strconv"

	"github.com/go-kratos/kratos/v2/log"
)

// ReviewAggregator 负责把多表 CDC 事件聚合成 ES 更新操作。
type ReviewAggregator struct {
	log *log.Helper
}

func NewReviewAggregator(logger log.Logger) *ReviewAggregator {
	return &ReviewAggregator{
		log: log.NewHelper(logger),
	}
}

type ESOperation struct {
	ReviewID int64
	UserID   int64
	StoreID  int64
	Delete   bool
	Doc      map[string]interface{}
}

func (a *ReviewAggregator) BuildOperations(msg *Msg) ([]ESOperation, error) {
	if msg == nil || msg.IsDdl {
		return nil, nil
	}
	var ops []ESOperation
	for _, row := range msg.Data {
		reviewID := toInt64(row["review_id"])
		if reviewID <= 0 {
			continue
		}
		op := ESOperation{
			ReviewID: reviewID,
			UserID:   toInt64(row["user_id"]),
			StoreID:  toInt64(row["store_id"]),
			Doc:      map[string]interface{}{},
		}
		switch msg.Table {
		case "review_info":
			if msg.Type == "DELETE" {
				op.Delete = true
			} else {
				op.Doc = buildReviewInfoDoc(row)
			}
		case "review_reply_info":
			if msg.Type == "DELETE" {
				op.Doc = map[string]interface{}{
					"has_reply": float64(0),
					"reply":     nil,
				}
			} else {
				op.Doc = map[string]interface{}{
					"has_reply": float64(1),
					"reply": map[string]interface{}{
						"reply_id":  row["reply_id"],
						"store_id":  row["store_id"],
						"content":   row["content"],
						"pic_info":  row["pic_info"],
						"video_info": row["video_info"],
						"update_at": row["update_at"],
						"create_at": row["create_at"],
					},
				}
			}
		case "review_appeal_info":
			if msg.Type == "DELETE" {
				op.Doc = map[string]interface{}{
					"appeal": nil,
				}
			} else {
				op.Doc = map[string]interface{}{
					"appeal": map[string]interface{}{
						"appeal_id":  row["appeal_id"],
						"store_id":   row["store_id"],
						"status":     row["status"],
						"reason":     row["reason"],
						"content":    row["content"],
						"pic_info":   row["pic_info"],
						"video_info": row["video_info"],
						"update_at":  row["update_at"],
						"create_at":  row["create_at"],
					},
				}
			}
		default:
			// 非目标表直接跳过，避免污染索引。
			continue
		}
		ops = append(ops, op)
	}
	return ops, nil
}

func buildReviewInfoDoc(row map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{
		"review_id":    row["review_id"],
		"order_id":     row["order_id"],
		"store_id":     row["store_id"],
		"user_id":      row["user_id"],
		"content":      row["content"],
		"score":        row["score"],
		"service_score": row["service_score"],
		"express_score": row["express_score"],
		"has_media":    row["has_media"],
		"anonymous":    row["anonymous"],
		"tags":         row["tags"],
		"pic_info":     row["pic_info"],
		"video_info":   row["video_info"],
		"status":       row["status"],
		"has_reply":    row["has_reply"],
		"op_reason":    row["op_reason"],
		"op_remarks":   row["op_remarks"],
		"op_user":      row["op_user"],
		"goods_snapshoot": row["goods_snapshoot"],
		"update_at":    row["update_at"],
		"create_at":    row["create_at"],
	}
}

func extractReviewIDs(msg *Msg) []int64 {
	ids := make(map[int64]struct{})
	addID := func(v interface{}) {
		id := toInt64(v)
		if id > 0 {
			ids[id] = struct{}{}
		}
	}
	for _, row := range msg.Data {
		addID(row["review_id"])
	}
	for _, row := range msg.Old {
		addID(row["review_id"])
	}
	out := make([]int64, 0, len(ids))
	for id := range ids {
		out = append(out, id)
	}
	return out
}

func toInt64(v interface{}) int64 {
	switch n := v.(type) {
	case nil:
		return 0
	case int:
		return int64(n)
	case int32:
		return int64(n)
	case int64:
		return n
	case float64:
		return int64(n)
	case string:
		id, _ := strconv.ParseInt(n, 10, 64)
		return id
	default:
		id, _ := strconv.ParseInt(fmt.Sprintf("%v", v), 10, 64)
		return id
	}
}
