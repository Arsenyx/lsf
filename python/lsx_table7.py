#!/usr/bin/env python3
import os
import stat
import time
from datetime import datetime
import pwd
import grp
import sys

def get_terminal_width():
    """Получаем ширину терминала"""
    try:
        width = os.get_terminal_size().columns
        return max(40, width)  # Минимум 40 символов
    except:
        return 80  # Значение по умолчанию

def human_readable_size(size):
    """Конвертируем размер в читаемый формат"""
    if size == 0:
        return "0B"
    
    units = ['B', 'K', 'M', 'G', 'T', 'P']
    unit_index = 0
    
    while size >= 1024 and unit_index < len(units) - 1:
        size /= 1024.0
        unit_index += 1
    
    # Форматируем вывод
    if unit_index == 0:
        return f"{int(size)}B"
    elif size < 10:
        return f"{size:.1f}{units[unit_index]}"
    else:
        return f"{int(size)}{units[unit_index]}"

def format_date(mod_time, compact=False):
    """Форматируем дату в зависимости от режима"""
    now = datetime.now()
    file_time = datetime.fromtimestamp(mod_time)
    
    if compact:
        # Если файл старше 6 месяцев, показываем год, иначе время
        delta = now - file_time
        if delta.days > 180:  # Старше 6 месяцев
            return file_time.strftime("%Y-%m-%d")
        else:
            return file_time.strftime("%m-%d %H:%M")
    else:
        return file_time.strftime("%Y-%m-%d %H:%M:%S")

def collect_file_data():
    """Собираем данные о файлах"""
    dirs = []
    hidden_dirs = []
    files = []
    hidden_files = []
    
    for item in os.listdir('.'):
        try:
            stat_info = os.stat(item)
            is_hidden = item.startswith('.')
            
            # Права доступа
            perms = stat.filemode(stat_info.st_mode)
            
            # Количество ссылок
            links = stat_info.st_nlink
            
            # Владелец и группа (можем не использовать)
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
            
            # Имя
            name = item
            
            data = {
                'perms': perms,
                'links': links,
                'owner': owner,
                'group': group,
                'size': size,
                'date': stat_info.st_mtime,
                'name': name,
                'is_dir': os.path.isdir(item)
            }
            
            if data['is_dir']:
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
    
    return dirs, hidden_dirs, files, hidden_files

def calculate_column_widths(all_data, terminal_width, compact_mode):
    """Вычисляем ширину колонок в зависимости от режима"""
    if compact_mode:
        # Компактный режим: только PERMS, LNK, SIZE, DATE, NAME
        base_widths = {
            'perms': 5,   # "PERMS"
            'links': 3,   # "LNK"
            'size': 4,    # "SIZE"
            'date': 11,   # "DATE" (в компактном формате)
            'name': 4,    # "NAME"
        }
        
        # Находим максимальные значения
        for category in all_data:
            for item in category:
                base_widths['perms'] = max(base_widths['perms'], len(item['perms']))
                base_widths['links'] = max(base_widths['links'], len(str(item['links'])))
                base_widths['size'] = max(base_widths['size'], len(item['size']))
                # Для даты используем длину форматированной строки
                formatted_date = format_date(item['date'], compact=True)
                base_widths['date'] = max(base_widths['date'], len(formatted_date))
                base_widths['name'] = max(base_widths['name'], len(item['name']))
        
        # Рассчитываем доступное место для имени
        required_width = (base_widths['perms'] + base_widths['links'] + 
                         base_widths['size'] + base_widths['date'] + 
                         5 * 3 + 4 * 2)  # 5 колонок
        
        available_for_name = terminal_width - required_width
        
        if available_for_name < 10:
            base_widths['name'] = 10
        elif base_widths['name'] > available_for_name:
            base_widths['name'] = available_for_name
        elif base_widths['name'] > 50:
            base_widths['name'] = 50
            
        return {
            'compact': True,
            'widths': base_widths,
            'columns': ['perms', 'links', 'size', 'date', 'name']
        }
    else:
        # Полный режим: все колонки
        base_widths = {
            'perms': 5,   # "PERMS"
            'links': 3,   # "LNK"
            'owner': 5,   # "OWNER"
            'group': 5,   # "GROUP"
            'size': 4,    # "SIZE"
            'date': 19,   # "DATE"
            'name': 4,    # "NAME"
        }
        
        # Находим максимальные значения
        for category in all_data:
            for item in category:
                base_widths['perms'] = max(base_widths['perms'], len(item['perms']))
                base_widths['links'] = max(base_widths['links'], len(str(item['links'])))
                base_widths['owner'] = max(base_widths['owner'], len(item['owner']))
                base_widths['group'] = max(base_widths['group'], len(item['group']))
                base_widths['size'] = max(base_widths['size'], len(item['size']))
                formatted_date = format_date(item['date'], compact=False)
                base_widths['date'] = max(base_widths['date'], len(formatted_date))
                base_widths['name'] = max(base_widths['name'], len(item['name']))
        
        # Рассчитываем доступное место для имени
        required_width = (base_widths['perms'] + base_widths['links'] + 
                         base_widths['owner'] + base_widths['group'] + 
                         base_widths['size'] + base_widths['date'] + 
                         7 * 3 + 4 * 2)  # 7 колонок
        
        available_for_name = terminal_width - required_width
        
        if available_for_name < 10:
            base_widths['name'] = 10
        elif base_widths['name'] > available_for_name:
            base_widths['name'] = available_for_name
        elif base_widths['name'] > 50:
            base_widths['name'] = 50
            
        return {
            'compact': False,
            'widths': base_widths,
            'columns': ['perms', 'links', 'owner', 'group', 'size', 'date', 'name']
        }

def print_table(title, items, config):
    """Печатаем таблицу"""
    if not items:
        return
    
    widths = config['widths']
    columns = config['columns']
    compact = config['compact']
    
    # Сортируем по имени
    items = sorted(items, key=lambda x: x['name'].lower())
    
    # Определяем границы таблицы
    col_count = len(columns)
    horiz = "─"
    
    # Верхняя граница
    top_border = "╭"
    for i, col in enumerate(columns):
        top_border += horiz * widths[col]
        if i < col_count - 1:
            top_border += "┬"
    top_border += "╮"
    print(top_border)
    
    # Заголовок таблицы
    total_width = sum(widths[col] for col in columns) + (col_count - 1) * 3 + 4
    title_padding = (total_width - len(title) - 2) // 2
    right_padding = total_width - len(title) - 2 - title_padding
    print(f"│{' ' * title_padding}{title}{' ' * right_padding}│")
    
    # Разделитель заголовка
    sep = "├"
    for i, col in enumerate(columns):
        sep += horiz * widths[col]
        if i < col_count - 1:
            sep += "┼"
    sep += "┤"
    print(sep)
    
    # Заголовки колонок
    headers = {
        'perms': 'PERMS',
        'links': 'LNK',
        'owner': 'OWNER',
        'group': 'GROUP',
        'size': 'SIZE',
        'date': 'DATE',
        'name': 'NAME'
    }
    
    header_row = "│"
    for i, col in enumerate(columns):
        if col in ['links', 'size']:  # Числовые колонки - выравнивание по правому краю
            header_row += f" {headers[col].rjust(widths[col])} │"
        else:
            header_row += f" {headers[col].ljust(widths[col])} │"
    print(header_row)
    
    # Разделитель данных
    print(sep.replace("├", "├").replace("┤", "┤"))
    
    # Данные
    for item in items:
        row = "│"
        
        for i, col in enumerate(columns):
            if col == 'date':
                value = format_date(item[col], compact=compact)
            else:
                value = str(item[col])
            
            # Обрезаем имя если нужно
            if col == 'name' and len(value) > widths[col]:
                value = value[:widths[col]-1] + "…"
            
            if col in ['links', 'size']:  # Числовые колонки
                row += f" {value.rjust(widths[col])} │"
            else:
                row += f" {value.ljust(widths[col])} │"
        
        print(row)
    
    # Нижняя граница
    bottom_border = "╰"
    for i, col in enumerate(columns):
        bottom_border += horiz * widths[col]
        if i < col_count - 1:
            bottom_border += "┴"
    bottom_border += "╯"
    print(bottom_border)
    print()

def main():
    # Получаем ширину терминала
    terminal_width = get_terminal_width()
    
    # Определяем режим в зависимости от ширины терминала
    compact_mode = terminal_width < 100  # Меньше 100 колонок - компактный режим
    
    if compact_mode:
        print(f"Terminal width: {terminal_width} (compact mode)")
    else:
        print(f"Terminal width: {terminal_width} (full mode)")
    
    # Собираем данные
    dirs, hidden_dirs, files, hidden_files = collect_file_data()
    
    # Группируем все данные
    all_data = [dirs, hidden_dirs, files, hidden_files]
    
    # Вычисляем конфигурацию таблицы
    config = calculate_column_widths(all_data, terminal_width, compact_mode)
    
    # Выводим таблицы
    if dirs:
        print_table("Directories", dirs, config)
    if hidden_dirs:
        print_table("Hidden Directories", hidden_dirs, config)
    if files:
        print_table("Files", files, config)
    if hidden_files:
        print_table("Hidden Files", hidden_files, config)
    
    if not dirs and not hidden_dirs and not files and not hidden_files:
        print("No files or directories found.")

if __name__ == "__main__":
    main()
