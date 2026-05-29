import { useState, useEffect } from 'react'
import { statsApi } from '../api/stats'

export function useDashboardStats() {
  const [data, setData] = useState<{
    totalCases: number
    pendingCases: number
    completedCases: number
    totalRulings: number
  } | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<Error | null>(null)

  useEffect(() => {
    const fetchStats = async () => {
      try {
        setLoading(true)
        const response = await statsApi.dashboard()
        setData(response.data as any)
      } catch (err) {
        setError(err as Error)
      } finally {
        setLoading(false)
      }
    }

    fetchStats()
  }, [])

  return { data, loading, error }
}
