import dayjs from 'dayjs'

export const formatDate = (date: string | Date, format = 'YYYY-MM-DD HH:mm:ss') => {
  return dayjs(date).format(format)
}

export const formatScore = (score: number) => {
  return score.toFixed(2)
}

export const getStageColor = (stage: string) => {
  const colors: Record<string, string> = {
    '待评分': 'yellow',
    '待裁定': 'orange',
    '已裁定': 'green',
    '已关闭': 'gray',
  }
  return colors[stage] || 'blue'
}

export const getPriorityColor = (priority: string) => {
  const colors: Record<string, string> = {
    '高': 'red',
    '中': 'orange',
    '低': 'green',
  }
  return colors[priority] || 'blue'
}

export const getEvidenceGradeColor = (grade: string) => {
  const colors: Record<string, string> = {
    'A': 'green',
    'B': 'blue',
    'C': 'orange',
    'D': 'red',
  }
  return colors[grade] || 'gray'
}
