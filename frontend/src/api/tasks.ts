import api from './client'
import { EvidenceTask, ApiResponse } from '../types'

export const taskApi = {
  list: () =>
    api.get<ApiResponse<EvidenceTask[]>>('/tasks'),
  
  complete: (id: number) =>
    api.post<ApiResponse<void>>(`/tasks/${id}/complete`),
}
