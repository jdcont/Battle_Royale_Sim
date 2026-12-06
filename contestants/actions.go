package contestants

var actionTyoe []string = []string{"Offensive", "Defensive", "Interact", "Recovery", "Movement", "Utility"}

var actionList []string = []string{"Melee Attack", "Range Attack", "Grapple", "Knock Out", "Push", "Hide", "Conceal",
	"Loot", "Brace", "Disengage", "Distract", "Incapacitate", "Conceal", "Backstab", "Deescalate", "Influence",
	"Deceive", "Rest", "Heal", "Tinker", "Set Trap", "Disguise", "Take Cover", "Explosive", "Run", "Walk", "Sneak",
	"Hunt", "Make Shelter", "Scavenge", "Steal", "Equip", "Protect", "Flee", "Sail", "Drive", "Ride", "Tame"}

var combatSolo []string = []string{"Melee Attack", "Range Attack", "Grapple", "Knock Out", "Disengage", "Hide", "Brace",
	"Take Cover", "Equip", "Deescalate", "Flee", "Incapacitate", "Conceal", "Backstab"}

var combatGroup []string = []string{"Melee Attack", "Range Attack", "Grapple", "Knock Out", "Disengage", "Hide", "Brace",
	"Take Cover", "Equip", "Deescalate", "Distract", "Protect", "Flee", "Incapacitate", "Conceal", "Backstab"}

var conversation []string = []string{"Trade", "Teamup", "Influence", "Deceive", "Inpire", "Provoke", "Deescalate"}

var recovery []string = []string{"Rest", "Heal", "Converse", "Take Watch", "Attack", "Steal", "Flee"}

type ActionType uint8

const (
	Offensive ActionType = iota
	Defensive
	Interact
	Recovery
	Movement
	Utility
)

type offensiveAction uint8

const (
	MeleeAttack offensiveAction = iota
	RangedAttack
	Grapple
	KnockOut
	Backstab
	Push
)

type defensiveAction uint8

const (
	Hide defensiveAction = iota
	Conceal
	Brace
	Disengage
	Incapacitate
	TakeCover
)

type interactAction uint8

const ()
