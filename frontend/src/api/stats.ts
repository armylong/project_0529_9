import api from './client'
import { ApiResponse } from '../types'

export const statsApi = {
  dashboard: () =>
    api.get<ApiResponse<{
      totalCases: number
      pendingCases: number
      completedCases: number
      totalRulings: number
    }>>('/stats/dashboard'),
  
  byRegion: () =>
    api.get<ApiResponse<Array<{ region: string; count: number }>>>('/stats/by-region'),
  
  byStage: () =>
    api.get<ApiResponse<Array<{ currentStage: string; count: number }>>>('/stats/by-stage'),
  
  byProductLine: () =>
    api.get<ApiResponse<Array<{ productLine: string; count: number }>>>('/stats/by-product-line'),
}
