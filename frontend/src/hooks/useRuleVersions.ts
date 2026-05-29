import { useState, useEffect } from 'react'
import { ruleVersionApi } from '../api/ruleVersions'
import { RuleVersion, PaginatedResponse } from '../types'

export function useRuleVersions(page = 1, pageSize = 10) {
  const [data, setData] = useState<PaginatedResponse<RuleVersion> | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<Error | null>(null)

  useEffect(() => {
    const fetchRuleVersions = async () => {
      try {
        setLoading(true)
        const response = await ruleVersionApi.list(page, pageSize)
        setData(response.data as PaginatedResponse<RuleVersion>)
      } catch (err) {
        setError(err as Error)
      } finally {
        setLoading(false)
      }
    }

    fetchRuleVersions()
  }, [page, pageSize])

  return { data, loading, error }
}
