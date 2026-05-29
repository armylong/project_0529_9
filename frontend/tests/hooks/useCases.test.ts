import { describe, it, expect, vi } from 'vitest'
import { renderHook, waitFor } from '@testing-library/react'
import { useCases } from '../src/hooks/useCases'
import axios from 'axios'

vi.mock('axios')

describe('useCases', () => {
  it('fetches cases successfully', async () => {
    const mockData = {
      data: {
        code: 200,
        message: 'success',
        data: {
          list: [
            { id: 1, caseNo: 'CASE001', leadAlias: '客户A' },
          ],
          total: 1,
          page: 1,
          pageSize: 10,
          totalPage: 1,
        },
      },
    }

    vi.mocked(axios.create).mockReturnValue({
      get: vi.fn().mockResolvedValue(mockData),
    } as any)

    const { result } = renderHook(() => useCases(1, 10))

    await waitFor(() => {
      expect(result.current.loading).toBe(false)
    })

    expect(result.current.data).toBeDefined()
    expect(result.current.error).toBeNull()
  })
})
