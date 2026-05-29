import { describe, it, expect, vi, beforeEach } from 'vitest'
import api from '../src/api/client'
import { caseApi } from '../src/api/cases'

vi.mock('../src/api/client')

describe('caseApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('lists cases with pagination', async () => {
    const mockResponse = {
      code: 200,
      message: 'success',
      data: {
        list: [],
        total: 0,
        page: 1,
        pageSize: 10,
        totalPage: 0,
      },
    }

    vi.mocked(api.get).mockResolvedValue(mockResponse)

    const result = await caseApi.list(1, 10)
    
    expect(api.get).toHaveBeenCalledWith('/cases?page=1&pageSize=10')
    expect(result).toEqual(mockResponse)
  })

  it('gets a single case by id', async () => {
    const mockResponse = {
      code: 200,
      message: 'success',
      data: {
        id: 1,
        caseNo: 'CASE001',
      },
    }

    vi.mocked(api.get).mockResolvedValue(mockResponse)

    const result = await caseApi.get(1)
    
    expect(api.get).toHaveBeenCalledWith('/cases/1')
    expect(result).toEqual(mockResponse)
  })

  it('creates a new case', async () => {
    const mockData = {
      caseNo: 'CASE001',
      leadAlias: '客户A',
      region: 'CN-NORTH',
      productLine: '企业服务',
      openedBy: '张三',
      currentStage: '待评分',
    }

    const mockResponse = {
      code: 201,
      message: 'created',
      data: { id: 1, ...mockData },
    }

    vi.mocked(api.post).mockResolvedValue(mockResponse)

    const result = await caseApi.create(mockData)
    
    expect(api.post).toHaveBeenCalledWith('/cases', mockData)
    expect(result).toEqual(mockResponse)
  })

  it('updates a case', async () => {
    const mockData = {
      currentStage: '待裁定',
    }

    const mockResponse = {
      code: 200,
      message: 'success',
      data: { id: 1, ...mockData },
    }

    vi.mocked(api.put).mockResolvedValue(mockResponse)

    const result = await caseApi.update(1, mockData)
    
    expect(api.put).toHaveBeenCalledWith('/cases/1', mockData)
    expect(result).toEqual(mockResponse)
  })

  it('deletes a case', async () => {
    const mockResponse = {
      code: 200,
      message: 'success',
      data: null,
    }

    vi.mocked(api.delete).mockResolvedValue(mockResponse)

    const result = await caseApi.delete(1)
    
    expect(api.delete).toHaveBeenCalledWith('/cases/1')
    expect(result).toEqual(mockResponse)
  })
})
