-- Initialize database schema for Channel Dispute Workbench

-- Create enum types
CREATE TYPE case_stage AS ENUM ('待评分', '待裁定', '已裁定', '已关闭');
CREATE TYPE evidence_grade AS ENUM ('A', 'B', 'C', 'D');
CREATE TYPE owner_type AS ENUM ('合作伙伴', '直销', '其他');

-- Create indexes for better performance
CREATE INDEX idx_cases_case_no ON dispute_cases(case_no);
CREATE INDEX idx_cases_region ON dispute_cases(region);
CREATE INDEX idx_cases_current_stage ON dispute_cases(current_stage);
CREATE INDEX idx_registrations_case_no ON registrations(case_no);
CREATE INDEX idx_interactions_case_no ON interactions(case_no);
CREATE INDEX idx_score_explanations_case_no ON score_explanations(case_no);
CREATE INDEX idx_rulings_case_no ON rulings(case_no);
