package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"
)

const (
	// Process switch behaviour
	SCHED_SWITCH_ON_IO  = "SWITCH_ON_IO"
	SCHED_SWITCH_ON_END = "SWITCH_ON_END"

	// IO finished behaviour
	IO_RUN_LATER     = "IO_RUN_LATER"
	IO_RUN_IMMEDIATE = "IO_RUN_IMMEDIATE"

	// Process stats
	STATE_RUNNING = "RUNNING"
	STATE_READY   = "READY"
	STATE_DONE    = "DONE"
	STATE_WAIT    = "BLOCKED"

	// Members of process structure
	PROC_CODE  = "code_"
	PROC_PC    = "pc_"
	PROC_ID    = "pid_"
	PROC_STATE = "proc_state_"

	// Things a process can do
	DO_COMPUTE = "cpu"
	DO_IO      = "io"
	DO_IO_DONE = "io_done"
)

type Scheduler struct {
	procInfo               []map[string]any
	processSwitchBehaviour string
	ioDoneBehaviour        string
	ioLength               int
	currProc               int
	ioFinishTimes          map[int][]int
}

func NewScheduler(processSwitchBehaviour, ioDoneBehavior string, ioLength int) *Scheduler {
	return &Scheduler{
		procInfo:               make([]map[string]any, 0),
		processSwitchBehaviour: processSwitchBehaviour,
		ioDoneBehaviour:        ioDoneBehavior,
		ioLength:               ioLength,
		ioFinishTimes:          make(map[int][]int),
	}
}

func (sched *Scheduler) NewProcess() int {
	procID := len(sched.procInfo)
	sched.procInfo = append(sched.procInfo, map[string]any{})
	sched.procInfo[procID][PROC_PC] = 0
	sched.procInfo[procID][PROC_ID] = procID
	sched.procInfo[procID][PROC_CODE] = []string{}
	sched.procInfo[procID][PROC_STATE] = STATE_READY

	return procID
}

// program looks like this:
//
//	c7,i,c1,i
//
// which means
//
//	compute for 7, then i/o, then compute for 1, then i/o
func (sched *Scheduler) LoadProgram(program string) {
	procID := sched.NewProcess()
	inst := sched.procInfo[procID][PROC_CODE].([]string)

	for token := range strings.SplitSeq(program, ",") {
		if len(token) > 2 {
			log.Fatalf("bad token: %s", token)
		}
		opcode := token[0]
		switch opcode {
		case 'c':
			t, err := strconv.ParseUint(token[1:], 10, 64)
			if err != nil {
				log.Fatalf("bad opcode: expected c<num>; got %s", string(opcode))
			}
			for range t {
				inst = append(inst, DO_COMPUTE)
			}
		case 'i':
			inst = append(inst, DO_IO, DO_IO_DONE)
		default:
			log.Fatalf("bad opcode %s (should be c or i)", string(opcode))
		}
	}

	sched.procInfo[procID][PROC_CODE] = inst
}

func (sched *Scheduler) Load(programDesc string) {
	procId := sched.NewProcess()
	tmp := strings.Split(programDesc, ":")
	if len(tmp) != 2 {
		log.Fatalf("Bad description (%s): Must be number <x:y>\n	where x is the number of instructions\n		and Y is the percent change that an instruction is CPU not IO", programDesc)
	}

	numInstructions, err := strconv.ParseInt(tmp[0], 10, 64)
	chanceCPU, err := strconv.ParseFloat(tmp[1], 64)
	if err != nil {
		log.Fatal("failed to parse program descriptions")
	}
	c := (sched.procInfo[procId][PROC_CODE]).([]string)
	for range numInstructions {
		if rand.Float64() < (chanceCPU / 100.0) {
			c = append(c, DO_COMPUTE)
		} else {
			c = append(c, DO_IO, DO_IO_DONE)
		}
	}
	sched.procInfo[procId][PROC_CODE] = c
}

func (sched *Scheduler) MoveToReady(expected string, pid int) {
	if pid == -1 {
		pid = sched.currProc
	}
	got := (sched.procInfo[pid][PROC_STATE]).(string)
	if got != expected {
		log.Fatalf("expected %v; got: %v", expected, got)
	}
	sched.procInfo[pid][PROC_STATE] = STATE_READY
}

func (sched *Scheduler) MoveToWait(expected string) {
	got := (sched.procInfo[sched.currProc][PROC_STATE]).(string)
	if got != expected {
		log.Fatalf("expected %v; got: %v", expected, got)
	}
	sched.procInfo[sched.currProc][PROC_STATE] = STATE_WAIT
}

func (sched *Scheduler) MoveToRunning(expected string) {
	got := (sched.procInfo[sched.currProc][PROC_STATE]).(string)
	if got != expected {
		log.Fatalf("expected %v; got: %v", expected, got)
	}
	sched.procInfo[sched.currProc][PROC_STATE] = STATE_RUNNING
}

func (sched *Scheduler) MoveToDone(expected string) {
	got := (sched.procInfo[sched.currProc][PROC_STATE]).(string)
	if got != expected {
		log.Fatalf("expected %v; got: %v", expected, got)
	}
	sched.procInfo[sched.currProc][PROC_STATE] = STATE_DONE
}

func (sched *Scheduler) NextProc(pid int) {
	if pid != -1 {
		sched.currProc = pid
		sched.MoveToRunning(STATE_READY)
		return
	}

	for pid := (sched.currProc + 1); pid < len(sched.procInfo); pid++ {
		got := (sched.procInfo[pid][PROC_STATE]).(string)
		if got == STATE_READY {
			sched.currProc = pid
			sched.MoveToRunning(STATE_READY)
			return
		}
	}

	for pid := range sched.currProc + 1 {
		got := (sched.procInfo[pid][PROC_STATE]).(string)
		if got == STATE_READY {
			sched.currProc = pid
			sched.MoveToRunning(STATE_READY)
			return
		}
	}

}

func (sched *Scheduler) GetNumProcesses() int {
	return len(sched.procInfo)
}

func (sched *Scheduler) GetNumInstructions(pid int) int {
	instructions := (sched.procInfo[pid][PROC_CODE]).([]string)
	return len(instructions)
}

func (sched *Scheduler) GetInstruction(pid, index int) string {
	instructions := (sched.procInfo[pid][PROC_CODE]).([]string)
	return instructions[index]
}

func (sched *Scheduler) GetNumActive() int {
	n := 0
	for pid := range len(sched.procInfo) {
		state := (sched.procInfo[pid][PROC_STATE]).(string)
		if state != STATE_DONE {
			n++
		}
	}
	return n
}

func (sched *Scheduler) GetNumRunnable() int {
	n := 0
	for pid := range len(sched.procInfo) {
		state := sched.procInfo[pid][PROC_STATE].(string)
		if state == STATE_READY || state == STATE_RUNNING {
			n++
		}
	}
	return n
}

func (sched *Scheduler) GetIOsInflight(currentTime int) int {
	n := 0
	for pid := range len(sched.procInfo) {
		for _, t := range sched.ioFinishTimes[pid] {
			if t > currentTime {
				n++
			}
		}
	}
	return n
}

func (sched *Scheduler) CheckForSwitch() {}

func (sched *Scheduler) Space(numColumns int) {
	for range numColumns {
		fmt.Printf("%10s", " ")
	}
}

func (sched *Scheduler) CheckIfDone() {
	n := sched.procInfo[sched.currProc][PROC_CODE].([]string)
	if len(n) == 0 {
		state := sched.procInfo[sched.currProc][PROC_STATE].(string)
		if state == STATE_RUNNING {
			sched.MoveToDone(STATE_RUNNING)
			sched.NextProc(-1)
		}
	}
}

func (sched *Scheduler) Run() (int, int, int) {
	clockTick := 0
	if len(sched.procInfo) == 0 {
		return 0, 0, 0
	}

	// track outstanding IOs, per process
	for pid := range len(sched.procInfo) {
		sched.ioFinishTimes[pid] = []int{}
	}

	// make first one active
	sched.currProc = 0
	sched.MoveToRunning(STATE_READY)

	// OUTPUT: headers for each column
	fmt.Printf("%s", "Time")
	for pid := range len(sched.procInfo) {
		fmt.Printf("%14s", fmt.Sprintf("PID:%2d", pid))
	}
	fmt.Printf("%14s", "CPU")
	fmt.Printf("%14s", "IOs")
	fmt.Println()

	ioBusy, cpuBusy := 0, 0

	for sched.GetNumActive() > 0 {
		clockTick++

		// check for IO finished
		ioDone := false
		for pid := range len(sched.procInfo) {
			if slices.Contains(sched.ioFinishTimes[pid], clockTick) {
				ioDone = true
				sched.MoveToReady(STATE_WAIT, pid)
				if sched.ioDoneBehaviour == IO_RUN_IMMEDIATE {
					// IO_RUN_IMMEDIATE
					if sched.currProc != pid {
						state := sched.procInfo[sched.currProc][PROC_STATE].(string)
						if state == STATE_RUNNING {
							sched.MoveToReady(STATE_RUNNING, -1)
						}
					}
					sched.NextProc(pid)
				} else {
					// IO_RUN_LATER
					if sched.processSwitchBehaviour == SCHED_SWITCH_ON_END && sched.GetNumRunnable() > 1 {
						// this means the process that issued the io should be run
						sched.NextProc(pid)
					}
					if sched.GetNumRunnable() == 1 {
						// this is the only thing to run: so run it
						sched.NextProc(pid)
					}

				}
				sched.CheckIfDone()
			}
		}

		// if current proc is RUNNING and has an instruction, execute it
		instructionToExecute := ""
		state := sched.procInfo[sched.currProc][PROC_STATE].(string)
		insLen := sched.procInfo[sched.currProc][PROC_CODE].([]string)
		if state == STATE_RUNNING && len(insLen) > 0 {
			instructionToExecute = insLen[0]
			sched.procInfo[sched.currProc][PROC_CODE] = insLen[1:]
			cpuBusy++
		}

		// OUTPUT: print what everyone is up to
		if ioDone {
			fmt.Printf("%3d*", clockTick)
		} else {
			fmt.Printf("%3d", clockTick)
		}
		for pid := range len(sched.procInfo) {
			if pid == sched.currProc && instructionToExecute != "" {
				fmt.Printf("%14s", ("RUN:" + instructionToExecute))
			} else {
				fmt.Printf("%14s", sched.procInfo[pid][PROC_STATE])
			}
		}

		// CPU output here: if no instruction executes, output a space, otherwise a 1
		if instructionToExecute == "" {
			fmt.Printf("%14s", " ")
		} else {
			fmt.Printf("%14s", "1")
		}

		// IO output here:
		numOutstanding := sched.GetIOsInflight(clockTick)
		if numOutstanding > 0 {
			fmt.Printf("%14s", fmt.Sprintf("%d", numOutstanding))
			ioBusy++
		} else {
			fmt.Printf("%10s", " ")
		}
		fmt.Println()

		// if this is an IO start instruction, switch to waiting state
		// and add an IO completion in the future.
		if instructionToExecute == DO_IO {
			sched.MoveToWait(STATE_RUNNING)
			a := sched.ioFinishTimes[sched.currProc]
			a = append(a, (clockTick + sched.ioLength + 1))
			sched.ioFinishTimes[sched.currProc] = a
			if sched.processSwitchBehaviour == SCHED_SWITCH_ON_IO {
				sched.NextProc(-1)
			}
		}

		// ENDCASE: check if currently running thing is out of instructions
		sched.CheckIfDone()
	}
	return cpuBusy, ioBusy, clockTick
}

type config struct {
	seed           int
	program        string
	processList    string
	ioLen          int
	switchBehavior string
	ioDoneBehavior string
	solve          bool
	printStats     bool
}

func aliasIntFlag(shortName, longName string, defaultVal int, usage string) int {
	val := defaultVal
	if shortName != "" {
		flag.IntVar(&val, shortName, val, usage)
	}
	if longName != "" {
		flag.IntVar(&val, longName, val, usage)
	}
	return val
}

func aliasStringFlag(shortName, longName, defaultVal, usage string) string {
	val := defaultVal
	if shortName != "" {
		flag.StringVar(&val, shortName, val, usage)
	}
	if longName != "" {
		flag.StringVar(&val, longName, val, usage)
	}
	return val
}

func aliasBoolFlag(shortName, longName string, defaultVal bool, usage string) bool {
	val := defaultVal
	if shortName != "" {
		flag.BoolVar(&val, shortName, val, usage)
	}
	if longName != "" {
		flag.BoolVar(&val, longName, val, usage)
	}
	return val
}

func (cfg *config) loadConfig() {
	cfg.seed = aliasIntFlag("s", "seed", 0, "The random seed")
	cfg.program = aliasStringFlag("P", "program", "", "More specific controls over program")
	cfg.processList = aliasStringFlag("l", "processlist", "", "A comma-separated list of processes to run, in the form X1:Y1,X2:Y2,... where X is the number of instructions that process should run, and Y the chances (from 0 to 100) that an instruction will use the CPU or issue an IO (i.e if Y is 100, a process will ONLY use the CPU and issue no I/O; if Y is 0, a process will only issue I/Os)")
	cfg.ioLen = aliasIntFlag("L", "iolength", 5, "How long an IO takes")
	cfg.switchBehavior = aliasStringFlag("S", "switch", "SWITCH_ON_IO", "When to switch between processes; SWITCH_ON_ID, SWITCH_ON_END")
	cfg.ioDoneBehavior = aliasStringFlag("I", "iodone", "IO_RUN_LATER", "Type of behaviour when IO ends; IO_RUN_LATER, IO_RUN_IMMEDIATE")
	cfg.solve = aliasBoolFlag("c", "", false, "Compute answers for me")
	cfg.printStats = aliasBoolFlag("p", "printstats", false, "Print statistics at end; only useful with -c flag (otherwise stats are not printed)")
}

func main() {
	var cfg config
	cfg.loadConfig()

	flag.Parse()

	rand.Seed(int64(cfg.seed))

	if cfg.switchBehavior != SCHED_SWITCH_ON_IO && cfg.switchBehavior != SCHED_SWITCH_ON_END {
		fmt.Fprintf(os.Stderr, "Invalid switch behavior: %s\n", cfg.switchBehavior)
		os.Exit(1)
	}

	if cfg.ioDoneBehavior != IO_RUN_IMMEDIATE && cfg.ioDoneBehavior != IO_RUN_LATER {
		fmt.Fprintf(os.Stderr, "Invalid IO done behavior: %s\n", cfg.ioDoneBehavior)
		os.Exit(1)
	}

	sched := NewScheduler(cfg.switchBehavior, cfg.ioDoneBehavior, cfg.ioLen)

	if cfg.program != "" {
		for _, v := range strings.Split(cfg.program, ":") {
			sched.LoadProgram(v)
		}
	} else {
		for _, v := range strings.Split(cfg.processList, ",") {
			sched.Load(v)
		}
	}

	if cfg.ioLen < 0 {
		fmt.Fprintf(os.Stderr, "Invalid IO length; got %d\n", cfg.ioLen)
		os.Exit(1)
	}

	if !cfg.solve {
		fmt.Println("Produce a trace of what happen when you run these processes: ")
		for pid := range sched.GetNumProcesses() {
			fmt.Printf("Process %d", pid)
			for inst := range sched.GetNumInstructions(pid) {
				fmt.Printf("  %s  ", sched.GetInstruction(pid, inst))
			}
			fmt.Println()
		}
		fmt.Print("Important behaviours:")
		fmt.Print("  System will switch when ")
		if cfg.switchBehavior == SCHED_SWITCH_ON_IO {
			fmt.Print("the current process is FINISHED or ISSUES AN IO")
		} else {
			fmt.Print("the current process is FINISHED")
		}
		fmt.Print("  After IOs, the process issuing the IO will ")
		if cfg.ioDoneBehavior == IO_RUN_IMMEDIATE {
			fmt.Print("run IMMEDIATELY")
		} else {
			fmt.Print("run LATER (when it is its turn")
		}
		fmt.Println()
		os.Exit(0)
	}
	cpuBusy, ioBusy, clockTick := sched.Run()

	if cfg.printStats {
		fmt.Println()
		fmt.Printf("Stats: Total Time %d\n", clockTick)
		fmt.Printf("Stats: CPU Busy %d (%.2f%%)\n", cpuBusy, 100.0*float64(cpuBusy)/float64(clockTick))
		fmt.Printf("Stats: IO Busy %d (%.2f%%)", ioBusy, 100.0*float64(ioBusy)/float64(clockTick))
		fmt.Println()
	}
}
