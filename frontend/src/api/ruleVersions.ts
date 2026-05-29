import api from './client'
import { RuleVersion, ApiResponse, PaginatedResponse } from '../types'

export const ruleVersionApi = {
  list: (page = 1, pageSize = 10) =>
    api.get<ApiResponse<PaginatedResponse<RuleVersion>>>(`/rule-versions?page=${page}&pageSize=${pageSize}`),
  
  get: (id: number) =>
    api.get<ApiResponse<RuleVersion>>(`/rule-versions/${id}`),
  
  create: (data: Partial<RuleVersion>) =>
    api.post<ApiResponse<RuleVersion>>('/rule-versions', data),
  
  update: (id: number, data: Partial<RuleVersion>) =>
    api.put<ApiResponse<RuleVersion>>(`/rule-versions/${id}`, data),
  
  delete: (id: number) =>
    api.delete<ApiResponse<void>>(`/rule-versions/${id}`),
  
  previewImpact: (id: number, caseNo: string) =>
    api.post<ApiResponse<any>>(`/rule-versions/${id}/preview?caseNo=${caseNo}`),
}
