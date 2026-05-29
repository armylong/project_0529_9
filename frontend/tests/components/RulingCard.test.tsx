import { render, screen } from '@testing-library/react'
import { describe, it, expect } from 'vitest'
import RulingCard from '../src/components/RulingCard'
import { Ruling } from '../src/types'

describe('RulingCard', () => {
  const mockRuling: Ruling = {
    id: 1,
    rulingNo: 'RUL001',
    caseNo: 'CASE001',
    ownerType: '合作伙伴',
    ownerName: '测试合作伙伴',
    reasonNarrative: '测试裁定原因',
    frozenScoreExplainNo: 'SE001',
    isConfirmed: false,
  }

  it('renders ruling details', () => {
    render(<RulingCard ruling={mockRuling} />)
    
    expect(screen.getByText('裁定记录')).toBeInTheDocument()
    expect(screen.getByText('RUL001')).toBeInTheDocument()
    expect(screen.getByText('合作伙伴 - 测试合作伙伴')).toBeInTheDocument()
    expect(screen.getByText('测试裁定原因')).toBeInTheDocument()
  })

  it('displays draft status when not confirmed', () => {
    render(<RulingCard ruling={mockRuling} />)
    
    expect(screen.getByText('草稿')).toBeInTheDocument()
  })

  it('displays confirmed status when confirmed', () => {
    const confirmedRuling = { ...mockRuling, isConfirmed: true }
    render(<RulingCard ruling={confirmedRuling} />)
    
    expect(screen.getByText('已确认')).toBeInTheDocument()
  })
})
