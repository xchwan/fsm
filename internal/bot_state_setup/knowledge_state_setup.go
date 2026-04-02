package bot_state_setup

func registerKnowledgeStates(r *Registry, hooks Hooks) {
	r.AddState(Knowledge, "", nil)
	r.AddState(Questioning, Knowledge, hooks.ResetQuestioning)
	r.AddState(ThanksForJoining, Knowledge, hooks.ResetThanksForJoining)
}
