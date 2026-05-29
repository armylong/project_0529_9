import { describe, it, expect } from 'vitest'
import { formatDate, formatScore, getStageColor, getPriorityColor, getEvidenceGradeColor } from '../src/utils/format'

describe('format utilities', () => {
  describe('formatDate', () => {
    it('formats date correctly', () => {
      const date = '2024-01-15T10:30:00Z'
      const formatted = formatDate(date, 'YYYY-MM-DD')
      expect(formatted).toBe('2024-01-15')
    })
  })

  describe('formatScore', () => {
    it('formats score to two decimal places', () => {
      expect(formatScore(85.123)).toBe('85.12')
      expect(formatScore(90)).toBe('90.00')
    })
  })

  describe('getStageColor', () => {
    it('returns correct color for each stage', () => {
      expect(getStageColor('待评分')).toBe('yellow')
      expect(getStageColor('待裁定')).toBe('orange')
      expect(getStageColor('已裁定')).toBe('green')
      expect(getStageColor('已关闭')).toBe('gray')
    })

    it('returns blue for unknown stage', () => {
      expect(getStageColor('未知')).toBe('blue')
    })
  })

  describe('getPriorityColor', () => {
    it('returns correct color for each priority', () => {
      expect(getPriorityColor('高')).toBe('red')
      expect(getPriorityColor('中')).toBe('orange')
      expect(getPriorityColor('低')).toBe('green')
    })

    it('returns blue for unknown priority', () => {
      expect(getPriorityColor('未知')).toBe('blue')
    })
  })

  describe('getEvidenceGradeColor', () => {
    it('returns correct color for each grade', () => {
      expect(getEvidenceGradeColor('A')).toBe('green')
      expect(getEvidenceGradeColor('B')).toBe('blue')
      expect(getEvidenceGradeColor('C')).toBe('orange')
      expect(getEvidenceGradeColor('D')).toBe('red')
    })

    it('returns gray for unknown grade', () => {
      expect(getEvidenceGradeColor('E')).toBe('gray')
    })
  })
})
