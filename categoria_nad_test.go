package nadadores_idade

import "testing"

func TestObterCategoria(t *testing.T) {

	tests := []struct {
		idade    int
		esperado string
	}{
		{5, "Infantil A"},
		{7, "Infantil A"},
		{8, "Infantil B"},
		{10, "Infantil B"},
		{11, "Juvenil A"},
		{13, "Juvenil A"},
		{14, "Juvenil B"},
		{17, "Juvenil B"},
		{18, "Sênior"},
		{25, "Sênior"},
		{3, "Idade inválida"},
	}

	for _, test := range tests {

		resultado := ObterCategoria(test.idade)

		if resultado != test.esperado {
			t.Errorf("Para idade %d esperava %s mas recebeu %s",
				test.idade, test.esperado, resultado)
		}
	}
}
