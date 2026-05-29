import api from './client'
import { ScoreExplanation, ApiResponse } from '../types'

export const scoreApi = {
  getByCaseNo: (caseNo: string) =>
    api.get<ApiResponse<ScoreExplanation>>(`/scores/case/${caseNo}`),
  
  calculate: (caseNo: string, ruleVersionNo: string) =>
    api.post<ApiResponse<ScoreExplanation>>('/scores/calculate', { caseNo, ruleVersionNo }),
  
  recalculate: (caseNo: string, ruleVersionNo: string) =>
    api.post<ApiResponse<ScoreExplanation>>(`/scores/recalculate/${caseNo}?ruleVersionNo=${ruleVersionNo}`),
}
