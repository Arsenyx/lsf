#!/bin/bash

# --- Собираем данные всех директорий и скрытых директорий ---
dirs=()
for d in */ .[!.]*/; do
    [ -e "$d" ] || continue
    dirs+=("$d")
done

# --- Собираем все строки таблицы в массив ---
rows=()
max_perm=0
max_links=0
max_owner=0
max_group=0
max_size=0
max_date=0
max_name=0

for d in "${dirs[@]}"; do
    perms=$(stat -c "%A" "$d")
    links=$(stat -c "%h" "$d")
    owner=$(stat -c "%U" "$d")
    group=$(stat -c "%G" "$d")
    size=$(du -sh -P "$d" 2>/dev/null | cut -f1)
    mtime=$(stat -c "%b %d %H:%M" "$d")
    name=$(basename "$d")

    rows+=("$perms|$links|$owner|$group|$size|$mtime|$name")

    # Обновляем максимальную ширину колонок
    (( ${#perms}  > max_perm  )) && max_perm=${#perms}
    (( ${#links}  > max_links )) && max_links=${#links}
    (( ${#owner}  > max_owner )) && max_owner=${#owner}
    (( ${#group}  > max_group )) && max_group=${#group}
    (( ${#size}   > max_size  )) && max_size=${#size}
    (( ${#mtime}  > max_date  )) && max_date=${#mtime}
    (( ${#name}   > max_name  )) && max_name=${#name}
done

# --- Вывод заголовка таблицы ---
total_width=$((max_perm + max_links + max_owner + max_group + max_size + max_date + max_name + 21))
printf '╭%0.s─' $(seq 1 $total_width)
echo "╮"
header="│ Directories & Hidden"
printf "%s%*s│\n" "$header" $((total_width - ${#header})) ""
printf '├%0.s─' $(seq 1 $total_width)
echo "┤"

# --- Заголовки колонок ---
printf "│ %-*s │ %-*s │ %-*s │ %-*s │ %-*s │ %-*s │ %-*s │\n" \
    $max_perm "PERMS" $max_links "LNK" $max_owner "OWNER" $max_group "GROUP" \
    $max_size "SIZE" $max_date "DATE" $max_name "NAME"
printf '├%0.s─' $(seq 1 $total_width)
echo "┤"

# --- Вывод директорий ---
for row in "${rows[@]}"; do
    IFS='|' read -r perms links owner group size mtime name <<< "$row"
    printf "│ %-*s │ %-*s │ %-*s │ %-*s │ %*s │ %-*s │ %-*s │\n" \
        $max_perm "$perms" $max_links "$links" $max_owner "$owner" $max_group "$group" \
        $max_size "$size" $max_date "$mtime" $max_name "$name"
done | sort -k7

# --- Нижняя рамка таблицы ---
printf '╰%0.s─' $(seq 1 $total_width)
echo "╯"

# --- Теперь файлы ---
files=$(ls -lh --color=always | grep "^-")
if [ -n "$files" ]; then
    echo
    printf '╭%0.s─' $(seq 1 $total_width)
    echo "╮"
    echo "│ Files"
    printf '├%0.s─' $(seq 1 $total_width)
    echo "┤"
    printf "│ %-*s │ %-*s │ %-*s │ %-*s │ %-*s │ %-*s │ %-*s │\n" \
        $max_perm "PERMS" $max_links "LNK" $max_owner "OWNER" $max_group "GROUP" \
        $max_size "SIZE" $max_date "DATE" $max_name "NAME"
    printf '├%0.s─' $(seq 1 $total_width)
    echo "┤"

    while IFS= read -r line; do
        perms=$(echo "$line" | awk '{print $1}')
        links=$(echo "$line" | awk '{print $2}')
        owner=$(echo "$line" | awk '{print $3}')
        group=$(echo "$line" | awk '{print $4}')
        size=$(echo "$line" | awk '{print $5}')
        mtime=$(echo "$line" | awk '{print $6 " " $7 " " $8}')
        name=$(echo "$line" | awk '{for(i=9;i<=NF;i++) printf "%s%s",$i,(i<NF?" ":"");print ""}')
        printf "│ %-*s │ %-*s │ %-*s │ %-*s │ %*s │ %-*s │ %-*s │\n" \
            $max_perm "$perms" $max_links "$links" $max_owner "$owner" $max_group "$group" \
            $max_size "$size" $max_date "$mtime" $max_name "$name"
    done <<< "$files"

    printf '╰%0.s─' $(seq 1 $total_width)
    echo "╯"
fi

