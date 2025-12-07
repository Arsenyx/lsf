#!/usr/bin/env python3
import os
import stat
import subprocess
from datetime import datetime
import pwd
import grp

# ---------------- utils ----------------

def get_terminal_width():
    try:
        return max(40, os.get_terminal_size().columns)
    except:
        return 80


def du_size(path):
    """Реальный размер как du -sh -P"""
    try:
        out = subprocess.check_output(
            ['du', '-sh', '-P', path],
            stderr=subprocess.DEVNULL
        )
        return out.decode().split('\t')[0]
    except:
        return "?"


def format_date(ts, compact=False):
    dt = datetime.fromtimestamp(ts)
    now = datetime.now()

    if compact:
        if (now - dt).days > 180:
            return dt.strftime("%Y-%m-%d")
        return dt.strftime("%m-%d %H:%M")
    return dt.strftime("%Y-%m-%d %H:%M:%S")


def table_total_width(widths, columns):
    # "│ " + data + " │"  → +3 на колонку, плюс левый │
    return sum(widths[c] + 3 for c in columns) + 1

# ---------------- data ----------------

def collect_file_data():
    dirs, hdirs, files, hfiles = [], [], [], []

    for name in os.listdir('.'):
        try:
            st = os.lstat(name)
            is_hidden = name.startswith('.')
            is_dir = stat.S_ISDIR(st.st_mode)

            data = {
                'perms': stat.filemode(st.st_mode),
                'links': st.st_nlink,
                'owner': pwd.getpwuid(st.st_uid).pw_name,
                'group': grp.getgrgid(st.st_gid).gr_name,
                'size': du_size(name),
                'date': st.st_mtime,
                'name': name,
            }

            target = (
                hdirs if is_hidden and is_dir else
                dirs if is_dir else
                hfiles if is_hidden else
                files
            )
            target.append(data)

        except Exception:
            continue

    return dirs, hdirs, files, hfiles

# ---------------- layout ----------------

def calculate_config(all_data, term_width, compact):
    if compact:
        columns = ['perms', 'links', 'size', 'date', 'name']
        widths = {
            'perms': len('PERMS'),
            'links': len('LNK'),
            'size': len('SIZE'),
            'date': len('DATE'),
            'name': len('NAME'),
        }
    else:
        columns = ['perms','links','owner','group','size','date','name']
        widths = {
            'perms': len('PERMS'),
            'links': len('LNK'),
            'owner': len('OWNER'),
            'group': len('GROUP'),
            'size': len('SIZE'),
            'date': len('DATE'),
            'name': len('NAME'),
        }

    for cat in all_data:
        for it in cat:
            widths['perms'] = max(widths['perms'], len(it['perms']))
            widths['links'] = max(widths['links'], len(str(it['links'])))
            widths['size']  = max(widths['size'],  len(it['size']))
            widths['name']  = max(widths['name'],  len(it['name']))

            if not compact:
                widths['owner'] = max(widths['owner'], len(it['owner']))
                widths['group'] = max(widths['group'], len(it['group']))

            d = format_date(it['date'], compact)
            widths['date'] = max(widths['date'], len(d))

    needed = table_total_width(widths, columns) - widths['name']
    avail = term_width - needed
    widths['name'] = max(10, min(avail, widths['name'], 50))

    return {'widths': widths, 'columns': columns, 'compact': compact}

# ---------------- print ----------------

def print_table(title, items, cfg):
    if not items:
        return

    w = cfg['widths']
    cols = cfg['columns']
    compact = cfg['compact']

    items = sorted(items, key=lambda x: x['name'].lower())
    h = "─"

    def line(l, m, r):
        return l + m.join(h * w[c] for c in cols) + r

    print(line("╭","┬","╮"))

    total = table_total_width(w, cols) - 2
    pad = (total - len(title)) // 2
    print(f"│{' '*pad}{title}{' '*(total-len(title)-pad)}│")

    print(line("├","┼","┤"))

    headers = {
        'perms':'PERMS','links':'LNK','owner':'OWNER',
        'group':'GROUP','size':'SIZE','date':'DATE','name':'NAME'
    }

    row = "│"
    for c in cols:
        align = str.rjust if c in ('links','size') else str.ljust
        row += " " + align(headers[c], w[c]) + " │"
    print(row)

    print(line("├","┼","┤"))

    for it in items:
        row = "│"
        for c in cols:
            val = (
                format_date(it[c], compact)
                if c == 'date' else str(it[c])
            )
            if c == 'name' and len(val) > w[c]:
                val = val[:w[c]-1] + "…"
            align = str.rjust if c in ('links','size') else str.ljust
            row += " " + align(val, w[c]) + " │"
        print(row)

    print(line("╰","┴","╯"))
    print()

# ---------------- main ----------------

def main():
    tw = get_terminal_width()
    compact = tw < 100

    dirs, hdirs, files, hfiles = collect_file_data()
    all_data = [dirs, hdirs, files, hfiles]

    cfg = calculate_config(all_data, tw, compact)

    if dirs: print_table("Directories", dirs, cfg)
    if hdirs: print_table("Hidden Directories", hdirs, cfg)
    if files: print_table("Files", files, cfg)
    if hfiles: print_table("Hidden Files", hfiles, cfg)


if __name__ == "__main__":
    main()

