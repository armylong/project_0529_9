import { render, screen } from '@testing-library/react'
import { describe, it, expect } from 'vitest'
import StageBadge from '../src/components/StageBadge'

describe('StageBadge', () => {
  it('renders with correct stage text', () => {
    render(<StageBadge stage="待评分" />)
    expect(screen.getByText('待评分')).toBeInTheDocument()
  })

  it('renders with different stages', () => {
    const stages = ['待评分', '待裁定', '已裁定', '已关闭']
    
    stages.forEach(stage => {
      const { unmount } = render(<StageBadge stage={stage} />)
      expect(screen.getByText(stage)).toBeInTheDocument()
      unmount()
    })
  })
})
