import { render, screen } from '@testing-library/react'
import { describe, it, expect } from 'vitest'
import GradeBadge from '../src/components/GradeBadge'

describe('GradeBadge', () => {
  it('renders with correct grade text', () => {
    render(<GradeBadge grade="A" />)
    expect(screen.getByText('A')).toBeInTheDocument()
  })

  it('renders with different grades', () => {
    const grades = ['A', 'B', 'C', 'D']
    
    grades.forEach(grade => {
      const { unmount } = render(<GradeBadge grade={grade} />)
      expect(screen.getByText(grade)).toBeInTheDocument()
      unmount()
    })
  })
})
