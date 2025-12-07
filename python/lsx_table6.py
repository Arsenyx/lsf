#!/usr/bin/env python3
import os
import stat
import time
from datetime import datetime
import pwd
import grp
import sys

def human_readable_size(size):
    for unit in ['B', 'K', 'M', 'G', 'T', 'P']:
        if size < 1024.0:
            return f"{size:3.1f}{unit}"
        size /= 1024.0
    return f"{size:.1f}P"

def print_table(title, files):
    if not files:
        return
    
    # Рассчитываем ширину колонок
    widths = {
        'perms': max(len(f[0]) for f in files),
        'links': max(len(str(f[1])) for f in files),
        'owner': max(len(f[2]) for f in files),
        'group': max(len(f[3]) for f in files),
        'size': max(len(f[4]) for f in files),
        'date': max(len(f[5]) for f in files),
        'name': min(50, max(len(f[6]) for f in files))  # ограничим имя
    }
    
    # Минимальные ширины для заголовков
    widths['perms'] = max(widths['perms'], 5)
    widths['links'] = max(widths['links'], 3)
    widths['owner'] = max(widths['owner'], 5)
    widths['group'] = max(widths['group'], 5)
    widths['size'] = max(widths['size'], 4)
    widths['date'] = max(widths['date'], 19)
    widths['name'] = max(widths['name'], 4)
    
    # Верхняя граница
    print("╭" + "─" * widths['perms'] + "┬" + 
          "─" * widths['links'] + "┬" +
          "─" * widths['owner'] + "┬" +
          "─" * widths['group'] + "┬" +
          "─" * widths['size'] + "┬" +
          "─" * widths['date'] + "┬" +
          "─" * widths['name'] + "╮")
    
    # Заголовок таблицы
    total_width = sum(widths.values()) + 6 * 3 + 4 * 2
    title_padding = (total_width - len(title) - 2) // 2
    print(f"│{' ' * title_padding}{title}{' ' * (total_width - len(title) - 2 - title_padding)}│")
    
    # Разделитель заголовка
    print("├" + "─" * widths['perms'] + "┼" + 
          "─" * widths['links'] + "┼" +
          "─" * widths['owner'] + "┼" +
          "─" * widths['group'] + "┼" +
          "─" * widths['size'] + "┼" +
          "─" * widths['date'] + "┼" +
          "─" * widths['name'] + "┤")
    
    # Заголовки колонок
    print(f"│ {('PERMS').ljust(widths['perms'])} │ "
          f"{('LNK').rjust(widths['links'])} │ "
          f"{('OWNER').ljust(widths['owner'])} │ "
          f"{('GROUP').ljust(widths['group'])} │ "
          f"{('SIZE').rjust(widths['size'])} │ "
          f"{('DATE').ljust(widths['date'])} │ "
          f"{('NAME').ljust(widths['name'])} │")
    
    # Разделитель данных
    print("├" + "─" * widths['perms'] + "┼" + 
          "─" * widths['links'] + "┼" +
          "─" * widths['owner'] + "┼" +
          "─" * widths['group'] + "┼" +
          "─" * widths['size'] + "┼" +
          "─" * widths['date'] + "┼" +
          "─" * widths['name'] + "┤")
    
    # Данные
    for file in sorted(files, key=lambda x: x[6].lower()):
        name = file[6]
        if len(name) > widths['name']:
            name = name[:widths['name']-1] + "…"
        
        print(f"│ {file[0].ljust(widths['perms'])} │ "
              f"{str(file[1]).rjust(widths['links'])} │ "
              f"{file[2].ljust(widths['owner'])} │ "
              f"{file[3].ljust(widths['group'])} │ "
              f"{file[4].rjust(widths['size'])} │ "
              f"{file[5].ljust(widths['date'])} │ "
              f"{name.ljust(widths['name'])} │")
    
    # Нижняя граница
    print("╰" + "─" * widths['perms'] + "┴" + 
          "─" * widths['links'] + "┴" +
          "─" * widths['owner'] + "┴" +
          "─" * widths['group'] + "┴" +
          "─" * widths['size'] + "┴" +
          "─" * widths['date'] + "┴" +
          "─" * widths['name'] + "╯")
    print()

def main():
    dirs = []
    hidden_dirs = []
    files = []
    hidden_files = []
    
    for item in os.listdir('.'):
        try:
            stat_info = os.stat(item)
            is_hidden = item.startswith('.')
            
            # Права
            perms = stat.filemode(stat_info.st_mode)
            
            # Количество ссылок
            links = stat_info.st_nlink
            
            # Владелец и группа
            try:
                owner = pwd.getpwuid(stat_info.st_uid).pw_name
            except:
                owner = str(stat_info.st_uid)
            
            try:
                group = grp.getgrgid(stat_info.st_gid).gr_name
            except:
                group = str(stat_info.st_gid)
            
            # Размер
            size = human_readable_size(stat_info.st_size)
            
            # Дата
            mtime = datetime.fromtimestamp(stat_info.st_mtime)
            date = mtime.strftime("%Y-%m-%d %H:%M:%S")
            
            data = (perms, links, owner, group, size, date, item)
            
            if os.path.isdir(item):
                if is_hidden:
                    hidden_dirs.append(data)
                else:
                    dirs.append(data)
            else:
                if is_hidden:
                    hidden_files.append(data)
                else:
                    files.append(data)
                    
        except Exception as e:
            continue
    
    if dirs:
        print_table("Directories", dirs)
    if hidden_dirs:
        print_table("Hidden Directories", hidden_dirs)
    if files:
        print_table("Files", files)
    if hidden_files:
        print_table("Hidden Files", hidden_files)
    
    if not dirs and not hidden_dirs and not files and not hidden_files:
        print("No files or directories found.")

if __name__ == "__main__":
    main()
