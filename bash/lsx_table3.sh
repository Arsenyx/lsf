#!/bin/bash

# Функция для вычисления ширины колонок
compute_widths() {
    max_perm=5
    max_links=3
    max_owner=5
    max_group=5
    max_size=4
    max_date=4
    max_name=4
    for row in "${rows[@]}"; do
        IFS='|' read -r type perms links owner group size date name <<< "$row"
        (( ${#perms}  > max_perm  )) && max_perm=${#perms}
        (( ${#links}  > max_links )) && max_links=${#links}
        (( ${#owner}  > max_owner )) && max_owner=${#owner}
        (( ${#group}  > max_group )) && max_group=${#group}
        (( ${#size}   > max_size  )) && max_size=${#size}
        (( ${#date}   > max_date  )) && max_date=${#date}
        (( ${#name}   > max_name  )) && max_name=${#name}
    done
}

# Функция для рисования рамки
draw_line() {
    local left="$1"; local mid="$2"; local right="$3"
    printf "%s" "$left"
    printf "%0.s─" $(seq 1 $max_perm); printf "%s" "$mid"
    printf "%0.s─" $(seq 1 $max_links); printf "%s" "$mid"
    printf "%0.s─" $(seq 1 $max_owner); printf "%s" "$mid"
    printf "%0.s─" $(seq 1 $max_group); printf "%s" "$mid"
    printf "%0.s─" $(seq 1 $max_size); printf "%s" "$mid"
    printf "%0.s─" $(seq 1 $max_date); printf "%s" "$mid"
    printf "%0.s─" $(seq 1 $max_name); printf "%s\n" "$right"
}

# Функция для вывода таблицы
print_table() {
    local title="$1"
    local data=("${!2}")

    # Вычисляем ширину колонок
    rows=("${data[@]}")
    compute_widths

    # Верхняя рамка и заголовок
    draw_line "╭" "┬" "╮"
    header="│ $title"
    printf "%s%*s│\n" "$header" $((max_perm + max_links + max_owner + max_group + max_size + max_date + max_name + 6 - ${#title})) ""
    draw_line "├" "┼" "┤"

    # Заголовки колонок
    printf "│ %-*s │ %-*s │ %-*s │ %-*s │ %-*s │ %-*s │ %-*s │\n" \
        $max_perm "PERMS" $max_links "LNK" $max_owner "OWNER" $max_group "GROUP" \
        $max_size "SIZE" $max_date "DATE" $max_name "NAME"
    draw_line "├" "┼" "┤"

    # Сортировка по имени и вывод
    for row in "${data[@]}"; do
        IFS='|' read -r type perms links owner group size date name <<< "$row"
        printf "│ %-*s │ %-*s │ %-*s │ %-*s │ %*s │ %-*s │ %-*s │\n" \
            $max_perm "$perms" $max_links "$links" $max_owner "$owner" $max_group "$group" \
            $max_size "$size" $max_date "$date" $max_name "$name"
    done | sort -k7

    draw_line "╰" "┴" "╯"
    echo
}

# --- Собираем данные ---
dirs=()
hidden_dirs=()
files=()
hidden_files=()

# Обычные директории
for d in */; do
    [ -e "$d" ] || continue
    perms=$(stat -c "%A" "$d")
    links=$(stat -c "%h" "$d")
    owner=$(stat -c "%U" "$d")
    group=$(stat -c "%G" "$d")
    size=$(du -sh -P "$d" 2>/dev/null | cut -f1)
    date=$(stat -c "%b %d %H:%M" "$d")
    name=$(basename "$d")
    dirs+=("dir|$perms|$links|$owner|$group|$size|$date|$name")
done

# Скрытые директории
for d in .[!.]*/; do
    [ -e "$d" ] || continue
    perms=$(stat -c "%A" "$d")
    links=$(stat -c "%h" "$d")
    owner=$(stat -c "%U" "$d")
    group=$(stat -c "%G" "$d")
    size=$(du -sh -P "$d" 2>/dev/null | cut -f1)
    date=$(stat -c "%b %d %H:%M" "$d")
    name=$(basename "$d")
    hidden_dirs+=("dir|$perms|$links|$owner|$group|$size|$date|$name")
done

# Обычные файлы
while IFS= read -r line; do
    perms=$(echo "$line" | awk '{print $1}')
    links=$(echo "$line" | awk '{print $2}')
    owner=$(echo "$line" | awk '{print $3}')
    group=$(echo "$line" | awk '{print $4}')
    size=$(echo "$line" | awk '{print $5}')
    date=$(echo "$line" | awk '{print $6 " " $7 " " $8}')
    name=$(echo "$line" | awk '{for(i=9;i<=NF;i++) printf "%s%s",$i,(i<NF?" ":"");print ""}')
    files+=("file|$perms|$links|$owner|$group|$size|$date|$name")
done < <(ls -lh --color=always | grep "^-")

# Скрытые файлы
while IFS= read -r line; do
    perms=$(echo "$line" | awk '{print $1}')
    links=$(echo "$line" | awk '{print $2}')
    owner=$(echo "$line" | awk '{print $3}')
    group=$(echo "$line" | awk '{print $4}')
    size=$(echo "$line" | awk '{print $5}')
    date=$(echo "$line" | awk '{print $6 " " $7 " " $8}')
    name=$(echo "$line" | awk '{for(i=9;i<=NF;i++) printf "%s%s",$i,(i<NF?" ":"");print ""}')
    hidden_files+=("file|$perms|$links|$owner|$group|$size|$date|$name")
done < <(ls -lh --color=always | grep "^-.*^\." || true)

# --- Вывод таблиц ---
[ ${#dirs[@]} -gt 0 ] && print_table "Directories" dirs[@]
[ ${#hidden_dirs[@]} -gt 0 ] && print_table "Hidden Directories" hidden_dirs[@]
[ ${#files[@]} -gt 0 ] && print_table "Files" files[@]
[ ${#hidden_files[@]} -gt 0 ] && print_table "Hidden Files" hidden_files[@]

