package seed

import (
	"database/sql"
	"fmt"
	"time"

	"commitment-risk-api/src/models"
)

func SeedData(db *sql.DB) error {
	if err := seedCustomers(db); err != nil {
		return fmt.Errorf("failed to seed customers: %w", err)
	}

	if err := seedRoadmapItems(db); err != nil {
		return fmt.Errorf("failed to seed roadmap items: %w", err)
	}

	if err := seedCommitments(db); err != nil {
		return fmt.Errorf("failed to seed commitments: %w", err)
	}

	if err := seedOwnerUpdates(db); err != nil {
		return fmt.Errorf("failed to seed owner updates: %w", err)
	}

	if err := seedDelayEvents(db); err != nil {
		return fmt.Errorf("failed to seed delay events: %w", err)
	}

	if err := seedCommunicationNotes(db); err != nil {
		return fmt.Errorf("failed to seed communication notes: %w", err)
	}

	if err := seedScoreRules(db); err != nil {
		return fmt.Errorf("failed to seed score rules: %w", err)
	}

	return nil
}

func seedCustomers(db *sql.DB) error {
	customers := []struct {
		name          string
		tier          string
		contractValue float64
	}{
		{"字节跳动", models.CustomerTierEnterprise, 5000000},
		{"阿里巴巴", models.CustomerTierEnterprise, 4500000},
		{"腾讯科技", models.CustomerTierEnterprise, 4200000},
		{"美团点评", models.CustomerTierPremium, 2800000},
		{"京东集团", models.CustomerTierPremium, 2500000},
		{"拼多多", models.CustomerTierPremium, 2200000},
		{"小米科技", models.CustomerTierStandard, 1500000},
		{"网易公司", models.CustomerTierStandard, 1200000},
		{"百度在线", models.CustomerTierStandard, 1000000},
		{"快手科技", models.CustomerTierBasic, 800000},
		{"滴滴出行", models.CustomerTierBasic, 600000},
		{"哔哩哔哩", models.CustomerTierBasic, 400000},
	}

	query := `INSERT INTO customers (name, tier, contract_value) VALUES ($1, $2, $3)`
	for _, c := range customers {
		_, err := db.Exec(query, c.name, c.tier, c.contractValue)
		if err != nil {
			return err
		}
	}
	return nil
}

func seedRoadmapItems(db *sql.DB) error {
	items := []struct {
		title       string
		description string
		stage       string
		targetDate  time.Time
	}{
		{"Q1产品发布", "第一季度核心产品功能发布", models.StageDevelopment, time.Now().AddDate(0, 1, 0)},
		{"数据分析平台", "构建企业级数据分析平台", models.StagePlanning, time.Now().AddDate(0, 2, 0)},
		{"移动端优化", "优化移动端用户体验", models.StageTesting, time.Now().AddDate(0, 0, 15)},
		{"API网关升级", "升级API网关架构", models.StageDiscovery, time.Now().AddDate(0, 3, 0)},
		{"安全合规改造", "完成安全合规改造", models.StageDevelopment, time.Now().AddDate(0, 1, 15)},
		{"性能优化项目", "系统性能优化", models.StageDeployment, time.Now().AddDate(0, 0, 7)},
		{"客户门户开发", "开发客户自助服务门户", models.StagePlanning, time.Now().AddDate(0, 4, 0)},
		{"AI功能集成", "集成AI智能功能", models.StageDiscovery, time.Now().AddDate(0, 5, 0)},
	}

	query := `INSERT INTO roadmap_items (title, description, stage, target_date) VALUES ($1, $2, $3, $4)`
	for _, item := range items {
		_, err := db.Exec(query, item.title, item.description, item.stage, item.targetDate)
		if err != nil {
			return err
		}
	}
	return nil
}

func seedCommitments(db *sql.DB) error {
	commitments := []struct {
		customerID  int
		itemID      int
		title       string
		description string
		windowEnd   time.Time
		status      string
	}{
		{1, 1, "字节跳动Q1交付承诺", "确保Q1产品按时交付给字节跳动", time.Now().AddDate(0, 0, 5), models.CommitmentStatusInProgress},
		{2, 2, "阿里巴巴数据平台承诺", "完成数据分析平台部署", time.Now().AddDate(0, 0, 10), models.CommitmentStatusPending},
		{3, 3, "腾讯移动端优化", "完成移动端优化工作", time.Now().AddDate(0, 0, 3), models.CommitmentStatusInProgress},
		{4, 4, "美团API升级", "API网关升级承诺", time.Now().AddDate(0, 0, 20), models.CommitmentStatusPending},
		{5, 5, "京东安全合规", "安全合规改造承诺", time.Now().AddDate(0, 0, 7), models.CommitmentStatusInProgress},
		{6, 6, "拼多多性能优化", "性能优化承诺", time.Now().AddDate(0, 0, 2), models.CommitmentStatusOverdue},
		{7, 7, "小米客户门户", "客户门户开发承诺", time.Now().AddDate(0, 0, 30), models.CommitmentStatusPending},
		{8, 8, "网易AI功能", "AI功能集成承诺", time.Now().AddDate(0, 0, 45), models.CommitmentStatusPending},
		{1, 3, "字节跳动移动优化", "移动端优化二期", time.Now().AddDate(0, 0, 12), models.CommitmentStatusPending},
		{2, 1, "阿里巴巴Q1交付", "Q1产品交付二期", time.Now().AddDate(0, 0, 8), models.CommitmentStatusInProgress},
	}

	query := `INSERT INTO commitments (customer_id, item_id, title, description, window_end, status) VALUES ($1, $2, $3, $4, $5, $6)`
	for i, c := range commitments {
		_, err := db.Exec(query, c.customerID, c.itemID, c.title, c.description, c.windowEnd, c.status)
		if err != nil {
			return fmt.Errorf("commitment %d: %w", i, err)
		}
	}
	return nil
}

func seedOwnerUpdates(db *sql.DB) error {
	updates := []struct {
		commitmentID int
		content      string
		author       string
	}{
		{1, "已完成80%的开发工作，正在进行测试", "张三"},
		{1, "测试进度顺利，预计按时交付", "李四"},
		{2, "已启动项目规划，需求确认中", "王五"},
		{3, "移动端优化已进入最后阶段", "张三"},
		{3, "性能测试通过，准备发布", "李四"},
		{5, "安全合规改造进度正常", "王五"},
		{6, "性能优化遇到技术难题，需要延期", "张三"},
		{9, "移动优化二期需求已确认", "李四"},
		{10, "Q1交付二期开发中", "王五"},
	}

	query := `INSERT INTO owner_updates (commitment_id, content, author) VALUES ($1, $2, $3)`
	for _, u := range updates {
		_, err := db.Exec(query, u.commitmentID, u.content, u.author)
		if err != nil {
			return err
		}
	}
	return nil
}

func seedDelayEvents(db *sql.DB) error {
	events := []struct {
		commitmentID int
		reason       string
		days         int
	}{
		{6, models.DelayReasonTechnicalIssue, 5},
		{6, models.DelayReasonResourceConstraint, 3},
		{3, models.DelayReasonCustomerRequest, 2},
		{5, models.DelayReasonDependency, 4},
	}

	query := `INSERT INTO delay_events (commitment_id, reason, days) VALUES ($1, $2, $3)`
	for _, e := range events {
		_, err := db.Exec(query, e.commitmentID, e.reason, e.days)
		if err != nil {
			return err
		}
	}
	return nil
}

func seedCommunicationNotes(db *sql.DB) error {
	notes := []struct {
		customerID int
		summary    string
		author     string
		noteType   string
	}{
		{1, "与字节跳动确认Q1交付细节", "张三", models.NoteTypeMeeting},
		{1, "发送产品更新邮件", "李四", models.NoteTypeEmail},
		{2, "阿里巴巴需求沟通电话", "王五", models.NoteTypeCall},
		{3, "腾讯技术方案讨论会", "张三", models.NoteTypeMeeting},
		{4, "美团项目进度同步", "李四", models.NoteTypeEmail},
		{5, "京东安全合规沟通", "王五", models.NoteTypeCall},
		{6, "拼多多延期通知", "张三", models.NoteTypeEmail},
		{7, "小米客户门户需求确认", "李四", models.NoteTypeMeeting},
	}

	query := `INSERT INTO communication_notes (customer_id, summary, author, type) VALUES ($1, $2, $3, $4)`
	for _, n := range notes {
		_, err := db.Exec(query, n.customerID, n.summary, n.author, n.noteType)
		if err != nil {
			return err
		}
	}
	return nil
}

func seedScoreRules(db *sql.DB) error {
	rules := []struct {
		name        string
		description string
		weight      float64
		category    string
		isActive    bool
	}{
		{"时间窗口紧迫度", "根据承诺窗口距离当前时间的紧迫程度计算风险", 0.30, models.RuleCategoryTimeWindow, true},
		{"更新频率", "根据负责人更新记录的频率计算风险", 0.25, models.RuleCategoryUpdateFrequency, true},
		{"顺延历史", "根据历史顺延次数和天数计算风险", 0.20, models.RuleCategoryDelayHistory, true},
		{"阶段不确定性", "根据路线图阶段的不确定性计算风险", 0.15, models.RuleCategoryStage, true},
		{"客户等级权重", "根据客户等级调整风险权重", 0.10, models.RuleCategoryCustomerTier, true},
	}

	query := `INSERT INTO score_rules (name, description, weight, category, is_active) VALUES ($1, $2, $3, $4, $5)`
	for _, r := range rules {
		_, err := db.Exec(query, r.name, r.description, r.weight, r.category, r.isActive)
		if err != nil {
			return err
		}
	}
	return nil
}
