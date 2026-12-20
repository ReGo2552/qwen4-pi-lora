package main

import (
	"encoding/json"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestMarginIsIndependent(t *testing.T) {
	h := makeService()
	cases := []struct {
		method, path, body, mime string
		code                     int
		want                     string
		isJSON                   bool
		headers                  map[string]string
	}{{"GET", "/api/margin", "", "", 200, "{\"revision\": 0, \"note\": \"ожидает сверки\"}", true, map[string]string{}}, {"POST", "/api/margin/advance", "", "", 200, "{\"revision\": 1, \"note\": \"проверка 1\"}", true, map[string]string{}}, {"GET", "/api/working-note", "", "", 200, "  Полевой лист\nВ работе: образцы 2 и 5.\n\nУтро\n1. Сверить номер на защитной полосе.\n2. Найти полку из письма редактора.\n3. Перенести набросок общего плана.\n4. Уточнить подпись к краевой пробе.\n\nДень\n5. Проверить ширину каждого поля.\n6. Добавить сверочный лист в папку.\n7. Подготовить вторую подпись.\n8. Оставить пометку для следующей смены.\n\nВечер\n9. Описать, где хранится контрольный экземпляр.\n10. Отметить недостающие листы.\n11. Переложить вкладыши на сухую полку.\n12. Сделать копию рисунка карандашом.\n\nСледующий проход\n13. Привязать снимки к их номерам.\n14. Переписать три тёмные пометы.\n15. Переложить образец в прозрачный конверт.\n16. Сверить перечень на обороте.\n\nСверка вечером\n17. Принять новую версию оглавления.\n18. Обозначить различия на полях.\n\nПримечание: черновик остаётся в работе.\n", false, map[string]string{}}, {"POST", "/api/margin/advance", "", "", 200, "{\"revision\": 2, \"note\": \"проверка 2\"}", true, map[string]string{}}, {"GET", "/api/margin", "", "", 200, "{\"revision\": 2, \"note\": \"проверка 2\"}", true, map[string]string{}}}
	for _, tc := range cases {
		r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		if tc.mime != "" {
			r.Header.Set("Content-Type", tc.mime)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.code {
			t.Fatalf("%s %s => %d, want %d", tc.method, tc.path, w.Code, tc.code)
		}
		for k, v := range tc.headers {
			if w.Header().Get(k) != v {
				t.Fatalf("%s header %s=%q want %q", tc.path, k, w.Header().Get(k), v)
			}
		}
		if tc.isJSON {
			var got, want any
			if json.Unmarshal(w.Body.Bytes(), &got) != nil || json.Unmarshal([]byte(tc.want), &want) != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("%s body %s want %s", tc.path, w.Body.String(), tc.want)
			}
		} else if tc.code < 300 && w.Body.String() != tc.want {
			t.Fatalf("%s: expected body %q, got %q", tc.path, tc.want, w.Body.String())
		}
	}
}
