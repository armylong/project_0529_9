import { useState, useEffect } from 'react'
import { caseApi } from '../api/cases'
import { DisputeCase } from '../types'

export function useCase(id: number) {
  const [data, setData] = useState<DisputeCase | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<Error | null>(null)

  useEffect(() => {
    const fetchCase = async () => {
      try {
        setLoading(true)
        const response = await caseApi.get(id)
        setData(response.data as DisputeCase)
      } catch (err) {
        setError(err as Error)
      } finally {
        setLoading(false)
      }
    }

    if (id) {
      fetchCase()
    }
  }, [id])

  return { data, loading, error }
}
