import api from './client'
import { Ruling, ApiResponse, PaginatedResponse } from '../types'

export const rulingApi = {
  list: (page = 1, pageSize = 10) =>
    api.get<ApiResponse<PaginatedResponse<Ruling>>>(`/rulings?page=${page}&pageSize=${pageSize}`),
  
  get: (id: number) =>
    api.get<ApiResponse<Ruling>>(`/rulings/${id}`),
  
  create: (data: Partial<Ruling>) =>
    api.post<ApiResponse<Ruling>>('/rulings', data),
  
  update: (id: number, data: Partial<Ruling>) =>
    api.put<ApiResponse<Ruling>>(`/rulings/${id}`, data),
  
  confirm: (id: number) =>
    api.post<ApiResponse<void>>(`/rulings/${id}/confirm`),
}
