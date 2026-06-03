package seed

import (
	"database/sql"
	"fmt"
	"log"
	"time"
)

type SeedData struct {
	Barcodes       []BarcodeSeed
	SKUs           []SKUSeed
	Templates      []TemplateSeed
	PricePeriods   []PricePeriodSeed
	Receipts       []ReceiptSeed
	LossRecords    []LossSeed
	RescaleResults []RescaleSeed
	RuleConfigs    []RuleSeed
	AnomalyRecords []AnomalySeed
}

type BarcodeSeed struct {
	Code             string
	Name             string
	ResponsiblePerson string
	Status           string
}

type SKUSeed struct {
	BarcodeCode string
	Code        string
	Type        string
	Batch       string
	Priority    int
	Remark      string
	Status      string
}

type TemplateSeed struct {
	RuleCode    string
	Threshold   float64
	Weight      float64
	EffectiveAt string
	ExpiredAt   string
	Description string
}

type PricePeriodSeed struct {
	BarcodeCode string
	AnomalyType string
	Severity    string
	HitReason   string
	Handler     string
	Deadline    string
	ClosedAt    string
	Status      string
}

type ReceiptSeed struct {
	EvidenceCode string
	Source       string
	Summary      string
	Attachment   string
	CollectedAt  string
	Confirmer    string
}

type LossSeed struct {
	MetricName   string
	Period       string
	CurrentValue float64
	TargetValue  float64
	Trend        string
	Explanation  string
}

type RescaleSeed struct {
	BarcodeCode string
	Operator    string
	Action      string
	PrevStatus  string
	NextStatus  string
	Reason      string
}

type RuleSeed struct {
	BatchNo         string
	ImportSource    string
	CheckResult     string
	ErrorCount      int
	SuccessCount    int
	SnapshotVersion string
	WeightsConfig   string
}

type AnomalySeed struct {
	Code             string
	Name             string
	ResponsiblePerson string
	Status           string
}

func GetSeedData() *SeedData {
	return &SeedData{
		Barcodes: []BarcodeSeed{
			{"BCD-2024-0001", "有机红富士苹果", "张丽华", "active"},
			{"BCD-2024-0002", "散养土鸡蛋", "李建国", "active"},
			{"BCD-2024-0003", "冷鲜三黄鸡", "王秀英", "pending_review"},
			{"BCD-2024-0004", "进口车厘子", "赵明远", "under_review"},
			{"BCD-2024-0005", "活基围虾", "陈晓峰", "active"},
			{"BCD-2024-0006", "有机西兰花", "刘美玲", "closed"},
			{"BCD-2024-0007", "黑猪五花肉", "周志强", "active"},
			{"BCD-2024-0008", "阳澄湖大闸蟹", "吴芳芳", "escalated"},
			{"BCD-2024-0009", "有机胡萝卜", "孙伟", "active"},
			{"BCD-2024-0010", "冰鲜鲈鱼", "郑海燕", "pending_review"},
			{"BCD-2024-0011", "本地小青菜", "黄丽娟", "active"},
			{"BCD-2024-0012", "草鸡蛋礼盒", "马国栋", "inactive"},
			{"BCD-2024-0013", "冰冻南美虾", "林小燕", "active"},
			{"BCD-2024-0014", "有机番茄", "杨秀芬", "under_review"},
			{"BCD-2024-0015", "散装大米", "何志明", "active"},
			{"BCD-2024-0016", "鲜切菠萝", "徐美琴", "closed"},
			{"BCD-2024-0017", "黑毛猪肉糜", "朱国华", "active"},
			{"BCD-2024-0018", "活鲫鱼", "胡建平", "pending_review"},
			{"BCD-2024-0019", "有机生菜", "高晓东", "active"},
			{"BCD-2024-0020", "澳洲和牛M5", "曹丽萍", "escalated"},
		},
		SKUs: []SKUSeed{
			{"BCD-2024-0001", "SKU-FR-0001", "水果", "BATCH-FR-2024Q1", 3, "当季主推品种，需关注称重精度", "active"},
			{"BCD-2024-0002", "SKU-EG-0002", "蛋奶", "BATCH-EG-2024Q1", 2, "散装称重，易碎需轻放", "active"},
			{"BCD-2024-0003", "SKU-MT-0003", "肉禽", "BATCH-MT-2024Q1", 4, "冷鲜品需控温，称重后贴标签", "active"},
			{"BCD-2024-0004", "SKU-FR-0004", "水果", "BATCH-FR-2024Q1", 5, "进口高价品，称重偏差容忍度低", "active"},
			{"BCD-2024-0005", "SKU-SP-0005", "水产", "BATCH-SP-2024Q1", 4, "活鲜称重需沥水，避免水分影响", "active"},
			{"BCD-2024-0006", "SKU-VG-0006", "蔬菜", "BATCH-VG-2024Q1", 1, "有机认证品种，称重需核对证书", "inactive"},
			{"BCD-2024-0007", "SKU-MT-0007", "肉禽", "BATCH-MT-2024Q1", 3, "黑猪品牌溢价，称重需精确到克", "active"},
			{"BCD-2024-0008", "SKU-SP-0008", "水产", "BATCH-SP-2024Q2", 5, "季节性高价品，需绑扎后称重", "active"},
			{"BCD-2024-0009", "SKU-VG-0009", "蔬菜", "BATCH-VG-2024Q1", 1, "根茎类称重去皮标准0.5g", "active"},
			{"BCD-2024-0010", "SKU-SP-0010", "水产", "BATCH-SP-2024Q1", 4, "冰鲜品称重需扣除冰衣重量", "active"},
			{"BCD-2024-0011", "SKU-VG-0011", "蔬菜", "BATCH-VG-2024Q2", 2, "叶菜类称重损耗率较高", "active"},
			{"BCD-2024-0012", "SKU-EG-0012", "蛋奶", "BATCH-EG-2024Q1", 2, "礼盒装按件计价，非称重品", "discontinued"},
			{"BCD-2024-0013", "SKU-SP-0013", "水产", "BATCH-SP-2024Q2", 3, "冷冻品称重含冰衣，需标注净重", "active"},
			{"BCD-2024-0014", "SKU-VG-0014", "蔬菜", "BATCH-VG-2024Q2", 2, "有机番茄称重需核对溯源码", "active"},
			{"BCD-2024-0015", "SKU-GN-0015", "粮油", "BATCH-GN-2024Q1", 1, "散装大米称重精度±5g", "active"},
		},
		Templates: []TemplateSeed{
			{"TMPL-STD-01", 0.5, 1.0, "2024-01-01T00:00:00Z", "2025-12-31T23:59:59Z", "标准生鲜称重模板，适用于常规果蔬肉禽"},
			{"TMPL-FRZ-02", 1.0, 1.2, "2024-01-01T00:00:00Z", "2025-06-30T23:59:59Z", "冷冻品称重模板，含冰衣扣除规则"},
			{"TMPL-LV-03", 0.2, 0.8, "2024-03-01T00:00:00Z", "2025-03-01T00:00:00Z", "活鲜称重模板，含沥水时间要求"},
			{"TMPL-ORG-04", 0.1, 1.5, "2024-01-01T00:00:00Z", "2025-12-31T23:59:59Z", "有机品称重模板，精度要求更高"},
			{"TMPL-IMP-05", 0.3, 2.0, "2024-06-01T00:00:00Z", "2024-12-31T23:59:59Z", "进口品称重模板，已过期需更新"},
			{"TMPL-PRM-06", 0.05, 1.8, "2024-01-01T00:00:00Z", "2025-12-31T23:59:59Z", "高端品称重模板，克级精度"},
			{"TMPL-EGG-07", 0.3, 0.9, "2024-01-01T00:00:00Z", "2024-09-30T23:59:59Z", "蛋品类称重模板，已过期"},
			{"TMPL-BLK-08", 5.0, 0.7, "2024-01-01T00:00:00Z", "2025-12-31T23:59:59Z", "大宗散装称重模板，适用于粮油"},
		},
		PricePeriods: []PricePeriodSeed{
			{"BCD-2024-0001", "价格不一致", "medium", "称重价签与系统价格差0.8元/kg", "张丽华", "2024-07-15T18:00:00Z", "", "open"},
			{"BCD-2024-0003", "秤模板过期", "high", "使用的TMPL-EGG-07已过期", "王秀英", "2024-07-10T18:00:00Z", "", "pending_review"},
			{"BCD-2024-0004", "条码价签不一致", "critical", "车厘子称重条码与价签品类不匹配", "赵明远", "2024-07-08T18:00:00Z", "", "under_review"},
			{"BCD-2024-0005", "复秤差异超标", "high", "活虾沥水后复秤差异达12%", "陈晓峰", "2024-07-20T18:00:00Z", "", "open"},
			{"BCD-2024-0006", "秤模板过期", "low", "西兰花称重使用过期模板", "刘美玲", "2024-06-30T18:00:00Z", "2024-07-01T10:00:00Z", "closed"},
			{"BCD-2024-0007", "价格不一致", "medium", "黑猪肉称重单价与促销价不一致", "周志强", "2024-07-18T18:00:00Z", "", "open"},
			{"BCD-2024-0008", "条码价签不一致", "critical", "大闸蟹称重条码对应品类错误", "吴芳芳", "2024-07-05T18:00:00Z", "", "escalated"},
			{"BCD-2024-0010", "复秤差异超标", "medium", "鲈鱼冰衣扣除后复秤差异8%", "郑海燕", "2024-07-22T18:00:00Z", "", "pending_review"},
			{"BCD-2024-0014", "秤模板过期", "high", "有机番茄使用非有机模板称重", "杨秀芬", "2024-07-12T18:00:00Z", "", "under_review"},
			{"BCD-2024-0018", "复秤差异超标", "medium", "活鲫鱼沥水后复秤差异9%", "胡建平", "2024-07-25T18:00:00Z", "", "open"},
			{"BCD-2024-0020", "条码价签不一致", "critical", "和牛称重条码与价签产地标注不符", "曹丽萍", "2024-07-03T18:00:00Z", "", "escalated"},
		},
		Receipts: []ReceiptSeed{
			{"EVD-RCPT-0001", "门店A-收银台3", "红富士苹果称重0.52kg，小票显示0.48kg，差异4g", "receipt_20240701_001.jpg", "2024-07-01T09:15:00Z", "张丽华"},
			{"EVD-RCPT-0002", "门店B-收银台1", "三黄鸡称重1.25kg，小票显示1.18kg，差异70g", "receipt_20240702_002.jpg", "2024-07-02T10:30:00Z", "王秀英"},
			{"EVD-RCPT-0003", "门店A-收银台5", "车厘子称重条码对应品类为蓝莓", "receipt_20240703_003.jpg", "2024-07-03T14:20:00Z", "赵明远"},
			{"EVD-RCPT-0004", "门店C-收银台2", "活基围虾沥水前1.5kg，沥水后1.32kg", "receipt_20240704_004.jpg", "2024-07-04T08:45:00Z", "陈晓峰"},
			{"EVD-RCPT-0005", "门店A-收银台1", "黑猪五花肉称重单价58元/kg，价签显示55元/kg", "receipt_20240705_005.jpg", "2024-07-05T11:00:00Z", "周志强"},
			{"EVD-RCPT-0006", "门店B-收银台4", "大闸蟹称重条码对应品类为普通河蟹", "receipt_20240706_006.jpg", "2024-07-06T16:30:00Z", "吴芳芳"},
			{"EVD-RCPT-0007", "门店A-收银台2", "鲈鱼冰衣扣除前0.8kg，扣除后0.74kg", "receipt_20240707_007.jpg", "2024-07-07T09:00:00Z", "郑海燕"},
			{"EVD-RCPT-0008", "门店C-收银台3", "有机番茄称重使用标准模板而非有机模板", "receipt_20240708_008.jpg", "2024-07-08T13:45:00Z", "杨秀芬"},
			{"EVD-RCPT-0009", "门店B-收银台1", "活鲫鱼称重0.65kg，复秤0.59kg，差异9%", "receipt_20240709_009.jpg", "2024-07-09T10:15:00Z", "胡建平"},
			{"EVD-RCPT-0010", "门店A-收银台4", "和牛M5称重条码标注产地为国产", "receipt_20240710_010.jpg", "2024-07-10T15:00:00Z", "曹丽萍"},
		},
		LossRecords: []LossSeed{
			{"水果类损耗率", "2024-Q2", 3.8, 2.5, "up", "夏季水果损耗率上升，主要因称重偏差和变质"},
			{"肉禽类损耗率", "2024-Q2", 2.1, 1.8, "up", "冷鲜肉称重后标签贴错导致退货增加"},
			{"水产类损耗率", "2024-Q2", 5.2, 3.0, "up", "活鲜沥水不充分导致称重差异大"},
			{"蔬菜类损耗率", "2024-Q2", 4.5, 3.5, "stable", "叶菜类称重损耗在可控范围内"},
			{"蛋奶类损耗率", "2024-Q2", 1.2, 1.0, "down", "蛋品称重精度提升，损耗下降"},
			{"进口品损耗率", "2024-Q2", 2.8, 1.5, "up", "进口水果称重偏差容忍度低，退货率偏高"},
			{"有机品损耗率", "2024-Q2", 3.5, 2.0, "up", "有机品称重需核对证书，流程耗时导致损耗"},
			{"冷冻品损耗率", "2024-Q2", 1.8, 1.5, "stable", "冰衣扣除规则执行较好，损耗稳定"},
		},
		RescaleResults: []RescaleSeed{
			{"BCD-2024-0001", "张丽华", "复秤通过", "pending_review", "active", "称重偏差在允许范围内"},
			{"BCD-2024-0003", "王秀英", "复秤差异超标", "active", "pending_review", "三黄鸡复秤差异达5.6%"},
			{"BCD-2024-0004", "赵明远", "条码修正", "pending_review", "under_review", "车厘子条码品类已修正"},
			{"BCD-2024-0005", "陈晓峰", "复秤差异超标", "active", "pending_review", "活虾沥水后差异12%"},
			{"BCD-2024-0006", "刘美玲", "模板更新", "pending_review", "closed", "西兰花称重模板已更新"},
			{"BCD-2024-0008", "吴芳芳", "升级处理", "under_review", "escalated", "大闸蟹品类错误需门店整改"},
			{"BCD-2024-0010", "郑海燕", "复秤通过", "pending_review", "active", "鲈鱼冰衣扣除后差异在允许范围"},
			{"BCD-2024-0018", "胡建平", "复秤差异超标", "active", "pending_review", "活鲫鱼沥水后差异9%"},
			{"BCD-2024-0020", "曹丽萍", "升级处理", "under_review", "escalated", "和牛产地标注错误需紧急整改"},
		},
		RuleConfigs: []RuleSeed{
			{"RULE-IMPORT-001", "门店A-Excel导入", "passed", 0, 15, "1.0", `{"receipt_anomaly_rate":0.20,"rescale_diff":0.15,"loss_amount":0.20,"anomaly_severity":0.15,"historical_freq":0.10,"processing_deadline":0.10,"evidence_completeness":0.10}`},
			{"RULE-IMPORT-002", "门店B-CSV导入", "failed", 3, 12, "1.0", `{"receipt_anomaly_rate":0.25,"rescale_diff":0.15,"loss_amount":0.20,"anomaly_severity":0.15,"historical_freq":0.10,"processing_deadline":0.05,"evidence_completeness":0.10}`},
			{"RULE-IMPORT-003", "总部-批量导入", "partial", 2, 18, "1.1", `{"receipt_anomaly_rate":0.20,"rescale_diff":0.15,"loss_amount":0.25,"anomaly_severity":0.15,"historical_freq":0.05,"processing_deadline":0.10,"evidence_completeness":0.10}`},
			{"RULE-IMPORT-004", "门店C-Excel导入", "pending", 0, 0, "1.0", `{"receipt_anomaly_rate":0.20,"rescale_diff":0.15,"loss_amount":0.20,"anomaly_severity":0.15,"historical_freq":0.10,"processing_deadline":0.10,"evidence_completeness":0.10}`},
			{"RULE-CALC-001", "系统默认配置", "passed", 0, 1, "1.0", `{"receipt_anomaly_rate":0.20,"rescale_diff":0.15,"loss_amount":0.20,"anomaly_severity":0.15,"historical_freq":0.10,"processing_deadline":0.10,"evidence_completeness":0.10}`},
		},
		AnomalyRecords: []AnomalySeed{
			{"EX-BAR-0001", "红富士苹果条码价签不一致", "张丽华", "open"},
			{"EX-TMPL-0002", "三黄鸡秤模板过期", "王秀英", "pending_review"},
			{"EX-BAR-0003", "车厘子条码品类错误", "赵明远", "under_review"},
			{"EX-RSC-0004", "活基围虾复秤差异超标", "陈晓峰", "open"},
			{"EX-TMPL-0005", "西兰花秤模板过期已更新", "刘美玲", "closed"},
			{"EX-PRC-0006", "黑猪肉称重单价不一致", "周志强", "open"},
			{"EX-BAR-0007", "大闸蟹条码品类错误", "吴芳芳", "escalated"},
			{"EX-RSC-0008", "鲈鱼冰衣扣除复秤差异", "郑海燕", "pending_review"},
			{"EX-TMPL-0009", "有机番茄使用非有机模板", "杨秀芬", "under_review"},
			{"EX-RSC-0010", "活鲫鱼沥水后复秤差异", "胡建平", "open"},
			{"EX-BAR-0011", "和牛产地标注错误", "曹丽萍", "escalated"},
			{"EX-PRC-0012", "散养土鸡蛋称重价签差异", "李建国", "open"},
			{"EX-TMPL-0013", "冰冻南美虾冰衣扣除规则过期", "林小燕", "pending_review"},
			{"EX-PRC-0014", "有机胡萝卜称重单价偏差", "孙伟", "open"},
			{"EX-PRC-0015", "鲜切菠萝称重去皮标准不一致", "徐美琴", "closed"},
		},
	}
}

func RunSeed(db *sql.DB) (map[string]int, error) {
	data := GetSeedData()
	counts := map[string]int{}

	barcodeIDs := map[string]int{}

	for _, b := range data.Barcodes {
		var id int
		err := db.QueryRow(
			"INSERT INTO weighing_barcodes (code, name, responsible_person, status) VALUES ($1, $2, $3, $4) ON CONFLICT (code) DO UPDATE SET name=$2 RETURNING id",
			b.Code, b.Name, b.ResponsiblePerson, b.Status,
		).Scan(&id)
		if err != nil {
			log.Printf("seed barcode %s: %v", b.Code, err)
			continue
		}
		barcodeIDs[b.Code] = id
		counts["barcodes"]++
	}

	for _, s := range data.SKUs {
		bid, ok := barcodeIDs[s.BarcodeCode]
		if !ok {
			log.Printf("seed sku %s: barcode %s not found", s.Code, s.BarcodeCode)
			continue
		}
		_, err := db.Exec(
			"INSERT INTO fresh_skus (barcode_id, code, type, batch, priority, remark, status) VALUES ($1, $2, $3, $4, $5, $6, $7) ON CONFLICT (code) DO NOTHING",
			bid, s.Code, s.Type, s.Batch, s.Priority, s.Remark, s.Status,
		)
		if err != nil {
			log.Printf("seed sku %s: %v", s.Code, err)
			continue
		}
		counts["skus"]++
	}

	for _, t := range data.Templates {
		effectiveAt, _ := time.Parse(time.RFC3339, t.EffectiveAt)
		var expiredAt interface{}
		if t.ExpiredAt != "" {
			et, err := time.Parse(time.RFC3339, t.ExpiredAt)
			if err == nil {
				expiredAt = et
			}
		}
		_, err := db.Exec(
			"INSERT INTO scale_templates (rule_code, threshold, weight, effective_at, expired_at, description) VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT (rule_code) DO NOTHING",
			t.RuleCode, t.Threshold, t.Weight, effectiveAt, expiredAt, t.Description,
		)
		if err != nil {
			log.Printf("seed template %s: %v", t.RuleCode, err)
			continue
		}
		counts["templates"]++
	}

	for _, p := range data.PricePeriods {
		bid, ok := barcodeIDs[p.BarcodeCode]
		if !ok {
			continue
		}
		var deadline, closedAt interface{}
		if p.Deadline != "" {
			if t, err := time.Parse(time.RFC3339, p.Deadline); err == nil {
				deadline = t
			}
		}
		if p.ClosedAt != "" {
			if t, err := time.Parse(time.RFC3339, p.ClosedAt); err == nil {
				closedAt = t
			}
		}
		_, err := db.Exec(
			"INSERT INTO price_periods (barcode_id, anomaly_type, severity, hit_reason, handler, deadline, closed_at, status) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)",
			bid, p.AnomalyType, p.Severity, p.HitReason, p.Handler, deadline, closedAt, p.Status,
		)
		if err != nil {
			log.Printf("seed price_period: %v", err)
			continue
		}
		counts["price_periods"]++
	}

	for _, r := range data.Receipts {
		collectedAt, _ := time.Parse(time.RFC3339, r.CollectedAt)
		_, err := db.Exec(
			"INSERT INTO anomaly_receipts (evidence_code, source, summary, attachment, collected_at, confirmer) VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT (evidence_code) DO NOTHING",
			r.EvidenceCode, r.Source, r.Summary, r.Attachment, collectedAt, r.Confirmer,
		)
		if err != nil {
			log.Printf("seed receipt %s: %v", r.EvidenceCode, err)
			continue
		}
		counts["receipts"]++
	}

	for _, l := range data.LossRecords {
		_, err := db.Exec(
			"INSERT INTO loss_records (metric_name, period, current_value, target_value, trend, explanation) VALUES ($1, $2, $3, $4, $5, $6)",
			l.MetricName, l.Period, l.CurrentValue, l.TargetValue, l.Trend, l.Explanation,
		)
		if err != nil {
			log.Printf("seed loss_record: %v", err)
			continue
		}
		counts["loss_records"]++
	}

	for _, r := range data.RescaleResults {
		bid, ok := barcodeIDs[r.BarcodeCode]
		if !ok {
			continue
		}
		_, err := db.Exec(
			"INSERT INTO rescale_results (barcode_id, operator, action, prev_status, next_status, reason) VALUES ($1, $2, $3, $4, $5, $6)",
			bid, r.Operator, r.Action, r.PrevStatus, r.NextStatus, r.Reason,
		)
		if err != nil {
			log.Printf("seed rescale_result: %v", err)
			continue
		}
		counts["rescale_results"]++
	}

	for _, rc := range data.RuleConfigs {
		_, err := db.Exec(
			"INSERT INTO rule_configs (batch_no, import_source, check_result, error_count, success_count, snapshot_version, weights_config) VALUES ($1, $2, $3, $4, $5, $6, $7) ON CONFLICT (batch_no) DO NOTHING",
			rc.BatchNo, rc.ImportSource, rc.CheckResult, rc.ErrorCount, rc.SuccessCount, rc.SnapshotVersion, rc.WeightsConfig,
		)
		if err != nil {
			log.Printf("seed rule_config %s: %v", rc.BatchNo, err)
			continue
		}
		counts["rule_configs"]++
	}

	for _, a := range data.AnomalyRecords {
		_, err := db.Exec(
			"INSERT INTO anomaly_records (code, name, responsible_person, status) VALUES ($1, $2, $3, $4) ON CONFLICT (code) DO NOTHING",
			a.Code, a.Name, a.ResponsiblePerson, a.Status,
		)
		if err != nil {
			log.Printf("seed anomaly_record %s: %v", a.Code, err)
			continue
		}
		counts["anomaly_records"]++
	}

	total := 0
	for _, c := range counts {
		total += c
	}
	counts["total"] = total

	log.Printf("Seed completed: %d records inserted", total)
	return counts, nil
}

func SeedCount() int {
	data := GetSeedData()
	return len(data.Barcodes) + len(data.SKUs) + len(data.Templates) +
		len(data.PricePeriods) + len(data.Receipts) + len(data.LossRecords) +
		len(data.RescaleResults) + len(data.RuleConfigs) + len(data.AnomalyRecords)
}

func FormatSeedCounts(counts map[string]int) string {
	return fmt.Sprintf("barcodes=%d, skus=%d, templates=%d, price_periods=%d, receipts=%d, loss_records=%d, rescale_results=%d, rule_configs=%d, anomaly_records=%d, total=%d",
		counts["barcodes"], counts["skus"], counts["templates"], counts["price_periods"],
		counts["receipts"], counts["loss_records"], counts["rescale_results"],
		counts["rule_configs"], counts["anomaly_records"], counts["total"])
}
