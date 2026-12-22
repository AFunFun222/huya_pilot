import type {
  Artifact,
  Candidate,
  CreateConventionPayload,
  CreatePayload,
  DeleteResult,
  Detail,
  Doc,
  DocumentContent,
  ExecutionRecord,
  KnowledgeData,
  KnowledgeSkill,
  KnowledgeSkillDraft,
  Message,
  OptimizeResult,
  PromptData,
  Requirement,
  ServiceOption,
  ServiceSelection,
  Step,
  StreamEvent,
} from './types'

interface Envelope<T> {
  code: number
  message: string
  data?: T
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch('/api' + path, {
    headers: { 'Content-Type': 'application/json' },
    ...init,
  })
  let body: Envelope<T>
  try {
    body = (await res.json()) as Envelope<T>
  } catch {
    throw new Error(`响应解析失败（HTTP ${res.status}）`)
  }
  if (!res.ok || body.code !== 0) {
    throw new Error(body.message || `请求失败（HTTP ${res.status}）`)
  }
  return body.data as T
}

export const api = {
  listRequirements(group = 'all'): Promise<Requirement[]> {
    return request<{ requirements: Requirement[] }>(`/requirements?group=${group}`).then((d) => d.requirements)
  },
  listServices(): Promise<ServiceOption[]> {
    return request<{ services: ServiceOption[] }>('/services').then((d) => d.services)
  },
  create(payload: CreatePayload): Promise<Requirement> {
    return request<{ requirement: Requirement }>('/requirements', {
      method: 'POST',
      body: JSON.stringify(payload),
    }).then((d) => d.requirement)
  },
  get(id: number): Promise<Detail> {
    return request<{ detail: Detail }>(`/requirements/${id}`).then((d) => d.detail)
  },
  start(id: number): Promise<void> {
    return request<void>(`/requirements/${id}/start`, { method: 'POST' })
  },
  submitOral(id: number, content: string, skip = false): Promise<void> {
    return request<void>(`/requirements/${id}/oral`, {
      method: 'POST',
      body: JSON.stringify({ content, skip }),
    })
  },
  cancel(id: number): Promise<void> {
    return request<void>(`/requirements/${id}/cancel`, { method: 'POST' })
  },
  deleteRequirement(id: number, confirmName: string): Promise<DeleteResult> {
    return request<DeleteResult>(`/requirements/${id}/delete`, {
      method: 'POST',
      body: JSON.stringify({ confirm_name: confirmName }),
    })
  },
  runStep(id: number, stepNo: number, cleanContext = false): Promise<void> {
    return request<void>(`/requirements/${id}/steps/${stepNo}/run`, {
      method: 'POST',
      body: JSON.stringify({ clean_context: cleanContext }),
    })
  },
  skipStep(id: number, stepNo: number): Promise<void> {
    return request<void>(`/requirements/${id}/steps/${stepNo}/skip`, { method: 'POST' })
  },
  rollback(id: number, stepNo: number): Promise<void> {
    return request<void>(`/requirements/${id}/steps/${stepNo}/rollback`, { method: 'POST' })
  },
  stopStep(id: number, stepNo: number): Promise<void> {
    return request<void>(`/requirements/${id}/steps/${stepNo}/stop`, { method: 'POST' })
  },
  confirm(
    id: number,
    stepNo: number,
    decision: string,
    comment = '',
    services: string[] = [],
    skipSplit = false,
  ): Promise<void> {
    return request<void>(`/requirements/${id}/steps/${stepNo}/confirm`, {
      method: 'POST',
      body: JSON.stringify({ decision, comment, services, skip_split: skipSplit }),
    })
  },
  messages(id: number): Promise<Message[]> {
    return request<{ messages: Message[] }>(`/requirements/${id}/messages`).then((d) => d.messages)
  },
  sendMessage(id: number, content: string): Promise<void> {
    return request<void>(`/requirements/${id}/messages`, {
      method: 'POST',
      body: JSON.stringify({ content }),
    })
  },
  stopChat(id: number): Promise<void> {
    return request<void>(`/requirements/${id}/chat/stop`, { method: 'POST' })
  },
  suggestServices(id: number): Promise<Candidate[]> {
    return request<{ candidates: Candidate[] }>(`/requirements/${id}/services/suggest`, { method: 'POST' }).then(
      (d) => d.candidates,
    )
  },
  cloneServices(id: number, services: ServiceSelection[]): Promise<void> {
    return request<void>(`/requirements/${id}/services/clone`, {
      method: 'POST',
      body: JSON.stringify({ services }),
    })
  },
  revealDocs(id: number): Promise<{ path: string }> {
    return request<{ path: string }>(`/requirements/${id}/reveal`, { method: 'POST' })
  },
  openInIDE(id: number): Promise<{ path: string; command: string }> {
    return request<{ path: string; command: string }>(`/requirements/${id}/open-ide`, { method: 'POST' })
  },
  artifacts(id: number): Promise<{ artifacts: Artifact[]; documents: Doc[] }> {
    return request<{ artifacts: Artifact[]; documents: Doc[] }>(`/requirements/${id}/artifacts`)
  },
  documents(id: number): Promise<Doc[]> {
    return request<{ artifacts: Artifact[]; documents: Doc[] }>(`/requirements/${id}/artifacts`).then((d) => d.documents)
  },
  documentContent(id: number, path: string): Promise<DocumentContent> {
    return request<DocumentContent>(`/requirements/${id}/document?path=${encodeURIComponent(path)}`)
  },
  record(id: number): Promise<ExecutionRecord> {
    return request<ExecutionRecord>(`/requirements/${id}/record`)
  },
  knowledge(): Promise<KnowledgeData> {
    return request<KnowledgeData>('/knowledge')
  },
  prompts(): Promise<PromptData> {
    return request<PromptData>('/prompts')
  },
  updatePrompt(stepNo: number, template: string): Promise<void> {
    return request<void>(`/prompts/${stepNo}`, {
      method: 'PUT',
      body: JSON.stringify({ template }),
    })
  },
  resetPrompt(stepNo: number): Promise<void> {
    return request<void>(`/prompts/${stepNo}`, { method: 'DELETE' })
  },
  distillKnowledge(id: number): Promise<KnowledgeData> {
    return request<KnowledgeData>(`/requirements/${id}/knowledge/distill`, { method: 'POST' })
  },
  createConvention(payload: CreateConventionPayload): Promise<KnowledgeSkill> {
    return request<{ skill: KnowledgeSkill }>('/knowledge/conventions', {
      method: 'POST',
      body: JSON.stringify(payload),
    }).then((d) => d.skill)
  },
  distillConvention(id: number): Promise<KnowledgeSkill> {
    return request<{ skill: KnowledgeSkill }>(`/requirements/${id}/knowledge/conventions/distill`, {
      method: 'POST',
    }).then((d) => d.skill)
  },
  optimizeKnowledge(skillIds: number[], instruction: string): Promise<OptimizeResult> {
    return request<OptimizeResult>('/knowledge/optimize', {
      method: 'POST',
      body: JSON.stringify({ skill_ids: skillIds, instruction }),
    })
  },
  deleteSkill(id: number): Promise<void> {
    return request<void>(`/knowledge/skills/${id}`, { method: 'DELETE' })
  },
  updateSkill(id: number, payload: KnowledgeSkillDraft): Promise<void> {
    return request<void>(`/knowledge/skills/${id}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    })
  },
  deleteKnowledgeRecord(id: number): Promise<void> {
    return request<void>(`/knowledge/records/${id}`, { method: 'DELETE' })
  },
  updateKnowledgeRecord(id: number, payload: { content: string; tags: string[] }): Promise<void> {
    return request<void>(`/knowledge/records/${id}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    })
  },
  stepLogs(id: number, stepNo: number, limit = 500): Promise<{ step: Step; events: StreamEvent[] }> {
    return request<{ step: Step; events: RawStepEvent[] }>(
      `/requirements/${id}/steps/${stepNo}/logs?limit=${limit}`,
    ).then((d) => ({
      step: d.step,
      events: d.events.map((e) => ({
        id: e.id,
        type: e.type,
        requirement_id: e.requirement_id,
        step_id: e.step_id,
        seq: e.seq,
        payload: parsePayload(e.payload_json),
        created_at: e.created_at,
      })),
    }))
  },
}

interface RawStepEvent {
  id: number
  type: string
  requirement_id: number
  step_id: number
  seq: number
  payload_json: string
  created_at: number
}

function parsePayload(raw: string): unknown {
  try {
    return JSON.parse(raw || '{}')
  } catch {
    return {}
  }
}
