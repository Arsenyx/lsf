#!/usr/bin/env python3
import os
import stat
import subprocess
from datetime import datetime
import pwd
import grp

# ---------------- config ----------------

ENABLE_COLOR = True
DU_CACHE = {}

RESET = "\033[0m"
BLUE  = "\033[34m"
CYAN  = "\033[36m"
GREEN = "\033[32m"

# ---------------- utils ----------------

def get_terminal_width():
    try:
        return max(40, os.get_terminal_size().columns)
    except:
        return 80


def human_size(n):
    for u in ['B','K','M','G','T']:
        if n < 1024:
            return f"{int(n)}{u}"
        n /= 1024
    return f"{int(n)}P"


def du_dir_size(path):
    if path in DU_CACHE:
        return DU_CACHE[path]
    try:
        out = subprocess.check_output(
            ['du', '-sh', '-P', path],
            stderr=subprocess.DEVNULL
        ).decode().split('\t')[0]
    except:
        out = "?"
    DU_CACHE[path] = out
    return out


def format_date(ts, compact=False):
    dt = datetime.fromtimestamp(ts)
    now = datetime.now()
    if compact and (now - dt).days < 180:
        return dt.strftime("%m-%d %H:%M")
    return dt.strftime("%Y-%m-%d")


def table_total_width(w, cols):
    return sum(w[c] + 3 for c in cols) + 1


def color_name(text, st):
    if not ENABLE_COLOR:
        return text
    if stat.S_ISLNK(st.st_mode):
        return CYAN + text + RESET
    if stat.S_ISDIR(st.st_mode):
        return BLUE + text + RESET
    if st.st_mode & stat.S_IXUSR:
        return GREEN + text + RESET
    return text

# ---------------- data ----------------

def collect():
    dirs, hdirs, files, hfiles = [], [], [], []

    for name in os.listdir('.'):
        try:
            st = os.lstat(name)
            hidden = name.startswith('.')
            is_link = stat.S_ISLNK(st.st_mode)

            # определяем цель ссылки
            target_is_dir = False
            target_name = None

            if is_link:
                try:
                    link_target = os.readlink(name)
                    target_name = os.path.basename(link_target)
                    try:
                        real = os.stat(name)
                        target_is_dir = stat.S_ISDIR(real.st_mode)
                    except:
                        pass
                except:
                    pass

            is_dir = stat.S_ISDIR(st.st_mode) or (is_link and target_is_dir)

            # отображаемое имя
            display = name
            if is_link and target_name:
                display = f"{name} -> {target_name}"

            # размер
            if is_link:
                size = human_size(st.st_size)
            elif is_dir:
                size = du_dir_size(name)
            else:
                size = human_size(st.st_size)

            data = {
                'perms': stat.filemode(st.st_mode),
                'links': st.st_nlink,
                'owner': pwd.getpwuid(st.st_uid).pw_name,
                'group': grp.getgrgid(st.st_gid).gr_name,
                'size': size,
                'date': st.st_mtime,
                'name': display,
                'raw': name,
                'st': st,
                'is_dir': is_dir
            }

            if is_dir:
                (hdirs if hidden else dirs).append(data)
            else:
                (hfiles if hidden else files).append(data)

        except:
            continue

    return dirs, hdirs, files, hfiles

# ---------------- layout ----------------

def calc_config(data, term_w, compact):
    cols = (
        ['perms','links','size','date','name']
        if compact else
        ['perms','links','owner','group','size','date','name']
    )

    w = {c: len(c.upper()) for c in cols}

    for cat in data:
        for i in cat:
            for c in cols:
                val = (
                    format_date(i['date'], compact)
                    if c == 'date' else str(i[c])
                )
                w[c] = max(w[c], len(val))

    need = table_total_width(w, cols) - w['name']
    avail = term_w - need
    w['name'] = max(12, min(avail, w['name'], 60))

    return {'widths': w, 'columns': cols, 'compact': compact}

# ---------------- print ----------------

def render(title, items, cfg):
    if not items:
        return

    w, cols, compact = cfg.values()
    h = "─"

    def border(l, m, r):
        return l + m.join(h * w[c] for c in cols) + r

    print(border("╭","┬","╮"))

    tot = table_total_width(w, cols) - 2
    pad = (tot - len(title)) // 2
    print(f"│{' '*pad}{title}{' '*(tot-len(title)-pad)}│")

    print(border("├","┼","┤"))

    hdr = "│"
    for c in cols:
        hdr += f" {c.upper().ljust(w[c])} │"
    print(hdr)

    print(border("├","┼","┤"))

    for i in sorted(items, key=lambda x: x['raw'].lower()):
        row = "│"
        for c in cols:
            if c == 'date':
                val = format_date(i[c], compact)
            elif c == 'name':
                val = color_name(i[c], i['st'])
            else:
                val = str(i[c])

            if c == 'name' and len(val) > w[c]:
                val = val[:w[c]-1] + "…"

            align = str.rjust if c in ('links','size') else str.ljust
            row += " " + align(val, w[c]) + " │"
        print(row)

    print(border("╰","┴","╯"))
    print()

# ---------------- main ----------------

def main():
    tw = get_terminal_width()
    compact = tw < 100

    data = collect()
    cfg = calc_config(data, tw, compact)

    titles = ["Directories","Hidden Directories","Files","Hidden Files"]
    for t, d in zip(titles, data):
        if d:
            render(t, d, cfg)

if __name__ == "__main__":
    main()

