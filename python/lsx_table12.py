#!/usr/bin/env python3
import os, stat, subprocess
from datetime import datetime
import pwd, grp

ENABLE_COLOR = True
DU_CACHE = {}

RESET = "\033[0m"
BLUE  = "\033[34m"
GREEN = "\033[32m"

# ---------- utils ----------

def human(n):
    for u in ['B','K','M','G','T']:
        if n < 1024:
            return f"{int(n)}{u}"
        n /= 1024
    return f"{int(n)}P"

def du(path):
    if path in DU_CACHE:
        return DU_CACHE[path]
    try:
        v = subprocess.check_output(
            ['du','-sh','-P',path],
            stderr=subprocess.DEVNULL
        ).decode().split('\t')[0]
    except:
        v = '?'
    DU_CACHE[path] = v
    return v

def fmt_date(ts, compact):
    dt = datetime.fromtimestamp(ts)
    return dt.strftime("%m-%d %H:%M") if compact else dt.strftime("%Y-%m-%d %H:%M:%S")

def color(name, is_dir, mode):
    if not ENABLE_COLOR:
        return name
    if is_dir:
        return BLUE + name + RESET
    if mode & stat.S_IXUSR:
        return GREEN + name + RESET
    return name

def term_width():
    try:
        return os.get_terminal_size().columns
    except:
        return 80

# ---------- collect ----------

def collect():
    dirs, hdirs, files, hfiles = [], [], [], []

    for name in os.listdir('.'):
        try:
            lst = os.lstat(name)
            hidden = name.startswith('.')
            broken = False

            try:
                st = os.stat(name)   # <<< КЛЮЧ: цель
            except:
                st = lst            # битая ссылка
                broken = True

            is_dir = stat.S_ISDIR(st.st_mode)

            # SIZE
            if broken:
                size = human(lst.st_size)
            elif is_dir:
                size = du(name)
            else:
                size = human(st.st_size)

            data = {
                'perms': stat.filemode(st.st_mode),
                'links': st.st_nlink,          # <<< ВАЖНО
                'owner': pwd.getpwuid(st.st_uid).pw_name,
                'group': grp.getgrgid(st.st_gid).gr_name,
                'size': size,
                'date': st.st_mtime,
                'name': name,
                'mode': st.st_mode,
                'is_dir': is_dir
            }

            if is_dir:
                (hdirs if hidden else dirs).append(data)
            else:
                (hfiles if hidden else files).append(data)

        except:
            continue

    return dirs, hdirs, files, hfiles

# ---------- layout ----------

def calc(cfg, w, compact):
    cols = (
        ['perms','links','size','date','name']
        if compact else
        ['perms','links','owner','group','size','date','name']
    )

    cw = {c: len(c.upper()) for c in cols}

    for section in cfg:
        for i in section:
            for c in cols:
                v = fmt_date(i['date'],compact) if c=='date' else str(i[c])
                cw[c] = max(cw[c], len(v))

    fixed = sum(cw[c]+3 for c in cols if c!='name') + 1
    cw['name'] = max(10, min(60, w - fixed))

    return cols, cw

# ---------- render ----------

def render(title, items, cols, cw, compact):
    h="─"

    def line(l,m,r): return l+m.join(h*cw[c] for c in cols)+r

    print(line("╭","┬","╮"))
    tw = sum(cw[c]+3 for c in cols)-1
    pad=(tw-len(title))//2
    print(f"│{' '*pad}{title}{' '*(tw-len(title)-pad)}│")
    print(line("├","┼","┤"))

    hdr="│"
    for c in cols:
        hdr+=f" {c.upper().ljust(cw[c])} │"
    print(hdr)
    print(line("├","┼","┤"))

    for i in sorted(items, key=lambda x:x['name'].lower()):
        row="│"
        for c in cols:
            if c=='date':
                v=fmt_date(i[c],compact)
            elif c=='name':
                v=color(i[c],i['is_dir'],i['mode'])
            else:
                v=str(i[c])
            row+=f" {v.rjust(cw[c]) if c in ('links','size') else v.ljust(cw[c])} │"
        print(row)

    print(line("╰","┴","╯"))
    print()

# ---------- main ----------

def main():
    tw = term_width()
    compact = tw < 100

    data = collect()
    cols, cw = calc(data, tw, compact)

    titles = ["Directories","Hidden Directories","Files","Hidden Files"]
    for t,sec in zip(titles,data):
        if sec:
            render(t,sec,cols,cw,compact)

if __name__ == "__main__":
    main()

