import { Badge } from '@mantine/core'

interface GradeBadgeProps {
  grade: string
}

function GradeBadge({ grade }: GradeBadgeProps) {
  const getColor = (grade: string) => {
    const colors: Record<string, string> = {
      'A': 'green',
      'B': 'blue',
      'C': 'orange',
      'D': 'red',
    }
    return colors[grade] || 'gray'
  }

  return (
    <Badge color={getColor(grade)} variant="light">
      {grade}
    </Badge>
  )
}

export default GradeBadge
