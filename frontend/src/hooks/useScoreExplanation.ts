import { useState, useEffect } from 'react'
import { scoreApi } from '../api/scores'
import { ScoreExplanation } from '../types'

export function useScoreExplanation(caseNo: string) {
  const [data, setData] = useState<ScoreExplanation | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<Error | null>(null)

  useEffect(() => {
    const fetchScore = async () => {
      try {
        setLoading(true)
        const response = await scoreApi.getByCaseNo(caseNo)
        setData(response.data as ScoreExplanation)
      } catch (err) {
        setError(err as Error)
      } finally {
        setLoading(false)
      }
    }

    if (caseNo) {
      fetchScore()
    }
  }, [caseNo])

  return { data, loading, error }
}
