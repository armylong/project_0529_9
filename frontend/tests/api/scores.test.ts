import { describe, it, expect, vi, beforeEach } from 'vitest'
import api from '../src/api/client'
import { scoreApi } from '../src/api/scores'

vi.mock('../src/api/client')

describe('scoreApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('gets score by case number', async () => {
    const mockResponse = {
      code: 200,
      message: 'success',
      data: {
        id: 1,
        scoreExplainNo: 'SE001',
        caseNo: 'CASE001',
        totalScore: 85,
      },
    }

    vi.mocked(api.get).mockResolvedValue(mockResponse)

    const result = await scoreApi.getByCaseNo('CASE001')
    
    expect(api.get).toHaveBeenCalledWith('/scores/case/CASE001')
    expect(result).toEqual(mockResponse)
  })

  it('calculates score', async () => {
    const mockResponse = {
      code: 201,
      message: 'created',
      data: {
        id: 1,
        scoreExplainNo: 'SE001',
        caseNo: 'CASE001',
        ruleVersionNo: 'RV001',
        totalScore: 85,
      },
    }

    vi.mocked(api.post).mockResolvedValue(mockResponse)

    const result = await scoreApi.calculate('CASE001', 'RV001')
    
    expect(api.post).toHaveBeenCalledWith('/scores/calculate', {
      caseNo: 'CASE001',
      ruleVersionNo: 'RV001',
    })
    expect(result).toEqual(mockResponse)
  })

  it('recalculates score', async () => {
    const mockResponse = {
      code: 200,
      message: 'success',
      data: {
        id: 1,
        scoreExplainNo: 'SE002',
        caseNo: 'CASE001',
        ruleVersionNo: 'RV002',
        totalScore: 90,
      },
    }

    vi.mocked(api.post).mockResolvedValue(mockResponse)

    const result = await scoreApi.recalculate('CASE001', 'RV002')
    
    expect(api.post).toHaveBeenCalledWith('/scores/recalculate/CASE001?ruleVersionNo=RV002')
    expect(result).toEqual(mockResponse)
  })
})
