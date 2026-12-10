## Оптимизация памяти (Инкремент 17)

В методе `(*MemoryRepository).GetUserURLs` добавлена преаллокация слайса `make([]model.URL, 0, count)` на основе предварительного подсчёта количества ссылок пользователя, что позволило избежать многократных реаллокаций при росте слайса через `append`.

Результат сравнения профилей (`go tool pprof -top -diff_base=profiles/base.pprof profiles/result.pprof`):

```text
File: repository.test
Type: alloc_space
Time: 2026-12-08 14:52:50 MSK
Showing nodes accounting for -8.52GB, 85.69% of 9.94GB total
Dropped 23 nodes (cum <= 0.05GB)
      flat  flat%   sum%        cum   cum%
   -8.52GB 85.69% 85.69%    -8.52GB 85.69%  github.com/JustTony97/url-shortener.git/internal/repository.(*MemoryRepository).GetUserURLs
         0     0% 85.69%    -8.52GB 85.71%  github.com/JustTony97/url-shortener.git/internal/repository.BenchmarkMemoryRepository_GetUserURLs
         0     0% 85.69%    -8.52GB 85.69%  testing.(*B).launch
         0     0% 85.69%    -8.52GB 85.71%  testing.(*B).runN
```
