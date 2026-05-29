export interface DisputeCase {
  id: number
  caseNo: string
  leadAlias: string
  region: string
  productLine: string
  openedBy: string
  currentStage: string
  createdAt: string
  updatedAt: string
  registrations?: Registration[]
  interactions?: Interaction[]
}

export interface Registration {
  id: number
  regNo: string
  caseNo: string
  partnerName: string
  registeredAt: string
  protectionExpiresAt: string
  contactHashMatched: boolean
  isFrozen: boolean
}

export interface Interaction {
  id: number
  interactionNo: string
  caseNo: string
  actorName: string
  actorOrgType: string
  occurredAt: string
  channel: string
  evidenceGrade: string
  isFrozen: boolean
}

export interface RuleVersion {
  id: number
  ruleVersionNo: string
  region: string
  effectiveFrom: string
  partnerProtectionDays: number
  directOverrideDays: number
  isActive: boolean
}

export interface ScoreExplanation {
  id: number
  scoreExplainNo: string
  caseNo: string
  ruleVersionNo: string
  registrationScore: number
  interactionScore: number
  territoryScore: number
  totalScore: number
  penaltyReason: string
  isFrozen: boolean
}

export interface Ruling {
  id: number
  rulingNo: string
  caseNo: string
  ownerType: string
  ownerName: string
  reasonNarrative: string
  frozenScoreExplainNo: string
  isConfirmed: boolean
}

export interface EvidenceTask {
  id: number
  taskNo: string
  caseNo: string
  taskType: string
  description: string
  priority: string
  status: string
  dueDate: string
  completedAt?: string
  assignedTo: string
}

export interface ApiResponse<T> {
  code: number
  message: string
  data: T
}

export interface PaginatedResponse<T> {
  list: T[]
  total: number
  page: number
  pageSize: number
  totalPage: number
}
