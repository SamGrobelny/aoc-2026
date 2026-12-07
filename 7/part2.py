import re
import sys

from z3 import Or, Real, Solver, sat, unsat

AT = re.compile(r"^(\w+) is at (\d+),(\d+)$")
OFFSET = re.compile(r"^(\w+) is ([+-]\d+),([+-]\d+) from (\w+)$")
BETWEEN = re.compile(r"^(\w+) is between (\w+) and (\w+)$")

vars = {}


def v(name):
    """Return the (x, y) unknowns for a name, creating them on first use."""
    if name not in vars:
        vars[name] = (Real(name + "_x"), Real(name + "_y"))
    return vars[name]


def main(path):
    s = Solver()
    with open(path) as f:
        for line in f:
            line = line.strip()
            if not line:
                continue
            if m := AT.match(line):
                ax, ay = v(m[1])
                s.add(ax == int(m[2]), ay == int(m[3]))
            elif m := OFFSET.match(line):
                ax, ay = v(m[1])
                bx, by = v(m[4])
                s.add(ax == bx + int(m[2]), ay == by + int(m[3]))
            elif m := BETWEEN.match(line):
                ax, ay = v(m[1])
                bx, by = v(m[2])
                cx, cy = v(m[3])
                s.add(2 * ax == bx + cx, 2 * ay == by + cy)
            else:
                raise ValueError(f"unparsed line: {line!r}")

    if s.check() != sat:
        raise SystemExit("no solution")

    model = s.model()
    xx, xy = v("X")
    val_x, val_y = model.evaluate(xx), model.evaluate(xy)

    s.add(Or(xx != val_x, xy != val_y))
    if s.check() != unsat:
        raise SystemExit("X is not uniquely determined")

    print(f"part 2: {val_x},{val_y}")


if __name__ == "__main__":
    main(sys.argv[1] if len(sys.argv) > 1 else "input.txt")
