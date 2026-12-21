-------------------------- MODULE Crash --------------------------
EXTENDS Naturals, FiniteSets
CONSTANTS Prepare, Commit, Profiles
VARIABLES fs, mode, pc, live, history, disk, stopped
vars == <<fs,mode,pc,live,history,disk,stopped>>
\* Each name means a complete reachable copy of its expected contents.
\* D = original destination, N = installed new, T = staged new
\* J = plan, B = independent backup, O = moved original, A = archive
Init == /\ fs \in Profiles
        /\ mode \in {"add","replace","keep"}
        /\ pc = 0 /\ stopped = FALSE
        /\ live = IF mode = "add" THEN {} ELSE {"D"}
        /\ disk = live /\ history = {live}
Step(next, names, flush) ==
    /\ pc' = next /\ live' = names
    /\ history' = IF flush THEN {names} ELSE history \cup {names}
    /\ UNCHANGED <<fs,mode,disk,stopped>>
Run == CASE pc = 0 -> Step(1,live \cup {"J"},FALSE)
         [] pc = 1 -> Step(2,live \cup {"T"},FALSE)
         [] pc = 2 -> Step(3,IF mode = "add" THEN live ELSE live \cup {"B"},FALSE)
         [] pc = 3 -> Step(4,live,Prepare)
         [] pc = 4 -> Step(5,IF mode = "add" THEN live ELSE (live \ {"D"}) \cup {"O"},FALSE)
         [] pc = 5 -> Step(6,IF mode = "keep" THEN (live \ {"O"}) \cup {"A"} ELSE live,FALSE)
         [] pc = 6 -> Step(7,(live \ {"T"}) \cup {"N"},FALSE)
         [] pc = 7 -> Step(8,live,Commit)
         [] pc = 8 -> Step(9,live \ {"O"},FALSE)
         [] pc = 9 -> Step(10,live \ {"B"},FALSE)
         [] pc = 10 -> Step(11,live \ {"J"},FALSE)
         [] pc = 11 -> Step(12,live,Commit)
         [] OTHER -> FALSE
\* Ordered prefix or arbitrary combinations of changed directory entries.
Stable == {n \in UNION history : \A h \in history : n \in h}
Images == IF fs = "NTFS" THEN history ELSE
          {Stable \cup s : s \in SUBSET ((UNION history) \ Stable)}
Crash == /\ disk' \in Images /\ stopped' = TRUE
         /\ UNCHANGED <<fs,mode,pc,live,history>>
Next == IF stopped THEN UNCHANGED vars ELSE Run \/ Crash
Safe == stopped =>
    /\ (mode = "add" \/ "D" \in disk \/ "N" \in disk \/
        {"J","B"} \subseteq disk \/ "A" \in disk \/ {"J","O"} \subseteq disk)
    /\ (mode # "keep" \/ "D" \in disk \/ "A" \in disk \/
        {"J","B"} \subseteq disk \/ {"J","O"} \subseteq disk)
    /\ (pc # 12 \/ ("N" \in disk /\ (mode # "keep" \/ "A" \in disk)))
NoSuccess == ~(stopped /\ pc=12 /\ mode="keep" /\ {"N","A"} \subseteq disk)
==================================================================
