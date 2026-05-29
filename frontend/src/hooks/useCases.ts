import { useState, useEffect } from 'react'
import { caseApi } from '../api/cases'
import { DisputeCase, PaginatedResponse } from '../types'

export function useCases(page = 1, pageSize = 10) {
  const [data, setData] = useState<PaginatedResponse<DisputeCase> | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<Error | null>(null)

  useEffect(() => {
    const fetchCases = async () => {
      try {
        setLoading(true)
        const response = await caseApi.list(page, pageSize)
        setData(response.data as PaginatedResponse<DisputeCase>)
      } catch (err) {
        setError(err as Error)
      } finally {
        setLoading(false)
      }
    }

    fetchCases()
  }, [page, pageSize])

  return { data, loading, error }
}
