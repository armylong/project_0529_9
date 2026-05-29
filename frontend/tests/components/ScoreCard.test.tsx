import { render, screen } from '@testing-library/react'
import { describe, it, expect } from 'vitest'
import ScoreCard from '../src/components/ScoreCard'
import { ScoreExplanation } from '../src/types'

describe('ScoreCard', () => {
  const mockScore: ScoreExplanation = {
    id: 1,
    scoreExplainNo: 'SE001',
    caseNo: 'CASE001',
    ruleVersionNo: 'RV001',
    registrationScore: 85,
    interactionScore: 90,
    territoryScore: 75,
    totalScore: 83,
    penaltyReason: '',
    isFrozen: false,
  }

  it('renders score details', () => {
    render(<ScoreCard score={mockScore} />)
    
    expect(screen.getByText('评分详情')).toBeInTheDocument()
    expect(screen.getByText('报备评分')).toBeInTheDocument()
    expect(screen.getByText('互动评分')).toBeInTheDocument()
    expect(screen.getByText('区域评分')).toBeInTheDocument()
    expect(screen.getByText('总分')).toBeInTheDocument()
  })

  it('displays frozen status when score is frozen', () => {
    const frozenScore = { ...mockScore, isFrozen: true }
    render(<ScoreCard score={frozenScore} />)
    
    expect(screen.getByText('已冻结')).toBeInTheDocument()
  })

  it('displays penalty reason when present', () => {
    const scoreWithPenalty = { ...mockScore, penaltyReason: '联系人信息不匹配' }
    render(<ScoreCard score={scoreWithPenalty} />)
    
    expect(screen.getByText(/扣分原因:/)).toBeInTheDocument()
  })
})
