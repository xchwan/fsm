package bot_state

func registerKnowledgeStates(r *Registry, hooks Hooks) {
	r.AddState(Knowledge, "", nil)
	r.AddState(Questioning, Knowledge, hooks.ResetQuestioning)
	r.AddState(ThanksForJoining, Knowledge, hooks.ResetThanksForJoining)
}
