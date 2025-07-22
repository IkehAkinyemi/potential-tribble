package main

import (
	"fmt"
	"log"
	"math/rand"
	"strconv"
	"strings"
	"time"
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
	processSwitchBehaviour any
	ioDoneBehaviour        any
	ioLength               int
	currProc               int
	ioFinishTimes          map[int][]time.Time
}

func NewScheduler(processSwitchBehaviour, ioDoneBehavior any, ioLength int) *Scheduler {
	return &Scheduler{
		procInfo:               make([]map[string]any, 10),
		processSwitchBehaviour: processSwitchBehaviour,
		ioDoneBehaviour:        ioDoneBehavior,
		ioLength:               ioLength,
		ioFinishTimes: make(map[int][]time.Time),
	}
}

func (sched *Scheduler) NewProcess() int {
	procID := len(sched.procInfo)
	sched.procInfo = append(sched.procInfo, nil)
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
	for _, token := range strings.Split(program, ",") {
		opcode := strings.Split(token, "")
		c := make([]string, len(opcode))
		switch opcode[0] {
		case "c":
			t, err := strconv.ParseUint(opcode[1], 10, 64)
			if err != nil {
				log.Fatalf("bad opcode: expected c<num>; got %#v", opcode)
			}
			for range t {
				c = append(c, DO_COMPUTE)
			}
			sched.procInfo[procID][PROC_CODE] = c
		case "i":
			c = append(c, DO_IO, DO_IO_DONE)
			sched.procInfo[procID][PROC_CODE] = c
		default:
			log.Fatalf("bad opcode %s (should be c or i)", opcode[0])
		}
	}
}

func (sched *Scheduler) Load(programDesc string) {
	procId := sched.NewProcess()
	tmp := strings.Split(programDesc, ":")
	if len(tmp) != 2 {
		log.Fatalf("Bad description (%s): Must be number <x:y>\n	where x is the number of instructions\n		and Y is the percent change that an instruction is CPU not IO", programDesc)
	}

	numInstructions, err := strconv.ParseInt(tmp[0], 10, 64)
	chanceCPU, err := strconv.ParseFloat(tmp[1], 10)
	if err != nil {
		log.Fatal("failed to parse program descriptions")
	}
	c := (sched.procInfo[procId][PROC_CODE]).([]string)
	for range numInstructions {
		if rand.Float64() < chanceCPU {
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
	if pid == -1 {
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
		if got != STATE_READY {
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

func (sched *Scheduler) GetIOsInflight(currentTime time.Time) int {
	n := 0
	for pid := range len(sched.procInfo) {
		for _, t := range sched.ioFinishTimes[pid] {
			if t.Before(currentTime) {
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
			sched.NextProc(1)
		}
	}
}

func (sched *Scheduler) Run() {
	clockTick := 0
	if len(sched.procInfo) == 0 {
		return
	}
	
	// track outstanding IOs, per process
	for pid := range len(sched.procInfo) {
		sched.ioFinishTimes[pid] = []time.Time{}
	}
	
	// make first one active
	sched.currProc = 0
	sched.MoveToRunning(STATE_READY)
	
	// OUTPUT: headers for each column
	fmt.Printf("%s", "Time")
	for pid := range len(sched.procInfo) {
		fmt.Printf("%14s", fmt.Sprintf("PID:%2d", pid))
	}
	fmt.Printf("%14%s", "CPU")
	fmt.Printf("%14%s", "IOs")
	fmt.Println()
	
	ioBusy, cpuBusy := 0, 0

	for sched.GetNumActive() > 0 {
		clockTick++
		
	}
}

func main() {

}
