import { describe, it, expect, vi } from 'vitest'
import { renderHook, waitFor } from '@testing-library/react'
import { useScoreExplanation } from '../src/hooks/useScoreExplanation'
import axios from 'axios'

vi.mock('axios')

describe('useScoreExplanation', () => {
  it('fetches score explanation successfully', async () => {
    const mockData = {
      data: {
        code: 200,
        message: 'success',
        data: {
          id: 1,
          scoreExplainNo: 'SE001',
          caseNo: 'CASE001',
          totalScore: 85,
        },
      },
    }

    vi.mocked(axios.create).mockReturnValue({
      get: vi.fn().mockResolvedValue(mockData),
    } as any)

    const { result } = renderHook(() => useScoreExplanation('CASE001'))

    await waitFor(() => {
      expect(result.current.loading).toBe(false)
    })

    expect(result.current.data).toBeDefined()
    expect(result.current.error).toBeNull()
  })
})
