import { Badge } from '@mantine/core'

interface StageBadgeProps {
  stage: string
}

function StageBadge({ stage }: StageBadgeProps) {
  const getColor = (stage: string) => {
    const colors: Record<string, string> = {
      '待评分': 'yellow',
      '待裁定': 'orange',
      '已裁定': 'green',
      '已关闭': 'gray',
    }
    return colors[stage] || 'blue'
  }

  return (
    <Badge color={getColor(stage)} variant="light">
      {stage}
    </Badge>
  )
}

export default StageBadge
