import api from './client'
import { DisputeCase, ApiResponse, PaginatedResponse } from '../types'

export const caseApi = {
  list: (page = 1, pageSize = 10) =>
    api.get<ApiResponse<PaginatedResponse<DisputeCase>>>(`/cases?page=${page}&pageSize=${pageSize}`),
  
  get: (id: number) =>
    api.get<ApiResponse<DisputeCase>>(`/cases/${id}`),
  
  create: (data: Partial<DisputeCase>) =>
    api.post<ApiResponse<DisputeCase>>('/cases', data),
  
  update: (id: number, data: Partial<DisputeCase>) =>
    api.put<ApiResponse<DisputeCase>>(`/cases/${id}`, data),
  
  delete: (id: number) =>
    api.delete<ApiResponse<void>>(`/cases/${id}`),
  
  getRegistrations: (caseNo: string) =>
    api.get<ApiResponse<any[]>>(`/cases/${caseNo}/registrations`),
  
  getInteractions: (caseNo: string) =>
    api.get<ApiResponse<any[]>>(`/cases/${caseNo}/interactions`),
  
  getTimeline: (caseNo: string) =>
    api.get<ApiResponse<any>>(`/cases/${caseNo}/timeline`),
}
