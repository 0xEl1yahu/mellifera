# Runs inside the container: one throwaway workspace, one package per planted bug, plus an unchanged control.
set -e; rm -rf /tmp/mut; mkdir /tmp/mut; cd /src; cp MODULE.bazel MODULE.bazel.lock .bazelrc .bazelversion /tmp/mut/; cd /tmp/mut
mk(){ mkdir -p $1; cp -r /src/waves $1/waves; [ -z "$2" ] || python3 - "$1/waves/$2" "$3" "$4" <<'P'
import sys; f,o,n=sys.argv[1:]; s=open(f).read(); assert s.count(o)==1,(f,s.count(o)); open(f,'w').write(s.replace(o,n))
P
}
command -v python3 >/dev/null || { echo "no python3"; exit 3; }
mk control
mk noclash src/lib.rt '                hold_clashing(clashes, t, held);
' ''
mk nodep src/lib.rt '        hold_late(edges, &at, &mut held);
' ''
mk emptywave src/lib.rt '        if w.len() == 0 {
            return false;
        }
' ''
mk specfalse specs/Lib.antt 'Mem d (wave W a) × Mem t (wave W b)' 'Mem d (wave W b) × Mem t (wave W b)'
bazel build --keep_going --noshow_progress --show_result=9 //control/waves //noclash/waves //nodep/waves //emptywave/waves //specfalse/waves 2>&1 | tail -150 || true
bazel shutdown; rm -rf /tmp/mut
