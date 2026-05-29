import { describe, it, expect, vi, beforeEach } from 'vitest'
import api from '../src/api/client'
import { rulingApi } from '../src/api/rulings'

vi.mock('../src/api/client')

describe('rulingApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('creates a ruling', async () => {
    const mockData = {
      rulingNo: 'RUL001',
      caseNo: 'CASE001',
      ownerType: '合作伙伴',
      ownerName: '测试合作伙伴',
      reasonNarrative: '测试裁定',
    }

    const mockResponse = {
      code: 201,
      message: 'created',
      data: { id: 1, ...mockData },
    }

    vi.mocked(api.post).mockResolvedValue(mockResponse)

    const result = await rulingApi.create(mockData)
    
    expect(api.post).toHaveBeenCalledWith('/rulings', mockData)
    expect(result).toEqual(mockResponse)
  })

  it('confirms a ruling', async () => {
    const mockResponse = {
      code: 200,
      message: 'success',
      data: { message: 'Ruling confirmed and evidence frozen' },
    }

    vi.mocked(api.post).mockResolvedValue(mockResponse)

    const result = await rulingApi.confirm(1)
    
    expect(api.post).toHaveBeenCalledWith('/rulings/1/confirm')
    expect(result).toEqual(mockResponse)
  })
})
