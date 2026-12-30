package main

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/api/internal/minutas"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/pesquisas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/producao"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// Spec 115, item 12b: toda pesquisa na internet fica registrada para a direção. Aqui está cada função que liga a PesquisaWeb num
// pedido à IA e o "onde" que ela grava; função nova quebra o teste até dizer a origem (ia.ComOrigemWeb) e entrar na prova.
var pontosDePesquisa = map[string]string{
	"producao.pedidoFundamentacao": "fundamentação",
	"producao.pedidoIAJuridica":    "ia jurídica",
	"producao.pedidoRedigir":       "redigir",
	"producao.pedidoAjustar":       "ajustar documento",
	"minutas.BuscarJurisprudencia": "jurisprudência",
	"minutas.BuscarNatJus":         "e-NatJus",
	"minutas.etapaWeb":             "minuta",
	"minutas.buscarPasso":          "pesquisa profunda",
	"producao.comPesquisaOficial":  "", // é quem liga nas quatro de cima
	"orquestrador.chamarInternet":  "", // a do chat já tem o registro dela, em pesquisas_web_caco
	"minutas.legislacaoDe":         "", // o campo da Minuta da API, não o do pedido à IA
}

func TestPesquisas_TodoPontoDoCodigoEstaNaProva(t *testing.T) {
	var ligam, criam []string
	for _, raiz := range []string{".", "../../internal", "../../nicho"} {
		err := filepath.WalkDir(raiz, func(caminho string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(caminho, ".go") || strings.HasSuffix(caminho, "_test.go") {
				return err
			}
			arquivo, err := parser.ParseFile(token.NewFileSet(), caminho, nil, parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			for _, decl := range arquivo.Decls {
				nome := arquivo.Name.Name + ".(fora de função)"
				if f, ok := decl.(*ast.FuncDecl); ok {
					nome = arquivo.Name.Name + "." + f.Name.Name
				}
				ast.Inspect(decl, func(n ast.Node) bool {
					if ligaPesquisa(n) {
						ligam = append(ligam, nome)
					}
					if s, ok := n.(*ast.SelectorExpr); ok && seletor(s) == "ia.NovoOpenAI" {
						criam = append(criam, nome)
					}
					return true
				})
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	slices.Sort(ligam)
	if achou, quer := slices.Compact(ligam), slices.Sorted(maps.Keys(pontosDePesquisa)); !slices.Equal(achou, quer) {
		t.Errorf("ligam a pesquisa na internet: %q\nna prova: %q", achou, quer)
	}
	if !slices.Equal(criam, []string{"main.montarModelo"}) {
		t.Errorf("criam o provedor de IA: %q, quer só o montarModelo, que põe o registro em volta", criam)
	}
}

// ligaPesquisa vê o ia.Pedido{PesquisaWeb: ...}, o p.PesquisaWeb = true e a chamada do comPesquisaOficial.
func ligaPesquisa(n ast.Node) bool {
	desliga := func(e ast.Expr) bool { i, ok := e.(*ast.Ident); return ok && i.Name == "false" }
	switch n := n.(type) {
	case *ast.CompositeLit:
		tipo, _ := n.Type.(*ast.SelectorExpr)
		if n.Type != nil && (tipo == nil || seletor(tipo) != "ia.Pedido") {
			return false
		}
		return slices.ContainsFunc(n.Elts, func(e ast.Expr) bool {
			kv, ok := e.(*ast.KeyValueExpr)
			if !ok {
				return false
			}
			campo, ok := kv.Key.(*ast.Ident)
			return ok && campo.Name == "PesquisaWeb" && !desliga(kv.Value)
		})
	case *ast.AssignStmt:
		for i, e := range n.Lhs {
			if s, ok := e.(*ast.SelectorExpr); ok && s.Sel.Name == "PesquisaWeb" && !desliga(n.Rhs[min(i, len(n.Rhs)-1)]) {
				return true
			}
		}
	case *ast.CallExpr:
		f, ok := n.Fun.(*ast.Ident)
		return ok && f.Name == "comPesquisaOficial"
	}
	return false
}

func seletor(s *ast.SelectorExpr) string {
	x, _ := s.X.(*ast.Ident)
	if x == nil {
		return ""
	}
	return x.Name + "." + s.Sel.Name
}

// pesquisador responde à pesquisa com um termo que ainda leva dado pessoal; ao resto, com um texto que serve de plano. Guarda o que recebeu.
type pesquisador struct{ recebeu []string }

func (q *pesquisador) Conversar(_ context.Context, p ia.Pedido) (ia.Resposta, error) {
	for _, m := range p.Mensagens {
		q.recebeu = append(q.recebeu, m.Texto)
	}
	if !p.PesquisaWeb {
		return ia.Resposta{Texto: "Qual é o prazo?"}, nil
	}
	return ia.Resposta{Texto: "O prazo de [NOME_0001] é de cinco anos.", TermosWeb: []string{"prazo do recurso de quiteria quixaba, CPF 529.982.247-25"},
		Citacoes: []ia.Citacao{{URL: "https://www.planalto.gov.br/lei", Titulo: "Lei"}}, Uso: ia.Uso{Modelo: p.Modelo, BuscasWeb: 1, CustoCentavos: 1.5}}, nil
}

// Cada ponto roda pelo caso de uso de verdade e deixa uma linha com a origem dele, a pessoa e o termo sem o dado; onde a pessoa
// digita, o nome do cadastro em minúscula não chega ao provedor.
func TestPesquisas_CadaPontoGravaComAOrigem(t *testing.T) {
	d, quem := cacoMontado(t, nil)
	provedor := &pesquisador{}
	d.m.modelo = pesquisas.Registrar(provedor, d.pool, minutas.NomesComPalavra(nomesDoEscritorio(d.pool)))
	gravarTeste(t, d.pool, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Quitéria Quixaba')`, quem.TenantID)
	daProducao(t, d, quem)
	doMinutoNM(t, d, quem)
	quer := slices.DeleteFunc(slices.Sorted(maps.Values(pontosDePesquisa)), func(onde string) bool { return onde == "" })
	rs, err := d.pool.Query(t.Context(), `SELECT onde, origem, resultado, usuario_id, p::text FROM pesquisas_web_documentos p WHERE tenant_id = $1 ORDER BY onde COLLATE "C"`, quem.TenantID)
	if err != nil {
		t.Fatal(err)
	}
	var gravados []string
	var onde, origem, resultado, linha string
	var pessoa pgtype.UUID
	_, err = pgx.ForEachRow(rs, []any{&onde, &origem, &resultado, &pessoa, &linha}, func() error {
		gravados = append(gravados, onde)
		daOrigem := ia.OrigemMinutoNM
		if slices.Contains([]string{"fundamentação", "ia jurídica", "redigir", "ajustar documento"}, onde) {
			daOrigem = ia.OrigemProducao
		}
		if origem != daOrigem || resultado != pesquisas.OK || pessoa != quem.UsuarioID {
			t.Errorf("%s: origem %q, resultado %q, pessoa certa %v", onde, origem, resultado, pessoa == quem.UsuarioID)
		}
		if !strings.Contains(linha, "prazo do recurso de [nome], CPF [CPF_0001]") || strings.Contains(linha, "quixaba") || strings.Contains(linha, "529.982") {
			t.Errorf("%s: a linha não está tarjada: %s", onde, linha)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(gravados, quer) {
		t.Errorf("gravaram %q, quer %q", gravados, quer)
	}
	if saiu := strings.Join(provedor.recebeu, "\n"); strings.Contains(saiu, "quixaba") || strings.Count(saiu, "[NOME_0001]") < 5 {
		t.Errorf("o provedor recebeu:\n%s", saiu)
	}
}

// comONome é o começo da resposta com o nome de volta no lugar do marcador.
const comONome = "O prazo de quiteria quixaba é"

// daProducao roda os quatro pontos da Produção; o redigir vai como no job, sem sessão.
func daProducao(t *testing.T, d dependencias, quem sessao.Identidade) {
	t.Helper()
	ctx := sessao.ComIdentidade(t.Context(), quem)
	if r, err := montarFundamentador(d.cfg, d.pool, d.m.modelo).Perguntar(ctx, quem.TenantID, "qual é o prazo da dívida de quiteria quixaba?", ""); err != nil || r.MotivoIA != "" || !strings.Contains(r.Resposta, comONome) {
		t.Fatal("fundamentação:", r.Resposta, r.MotivoIA, err)
	}
	ij := montarIAJuridica(d.cfg, d.pool, usuario.New(d.pool).Nomes, d.m)
	ij.TemChave = func(context.Context) bool { return true }
	if r, err := ij.Perguntar(ctx, quem.TenantID, producao.Pergunta{Pergunta: "qual é o prazo de quiteria quixaba?"}); err != nil || !strings.Contains(r.Resposta, comONome) {
		t.Fatal("ia jurídica:", r.Resposta, err)
	}
	doc, err := ij.Redigir(t.Context(), quem.TenantID, producao.PedidoRedigir{Categoria: "documento", TipoDocumento: "Procuração", Pedido: "ad judicia", AutorID: quem.UsuarioID})
	if err != nil {
		t.Fatal("redigir:", err)
	}
	if _, err := ij.AjustarDocumento(ctx, quem.TenantID, uuidDe(t, doc.ID), "troque o prazo"); err != nil {
		t.Fatal("ajustar documento:", err)
	}
}

// doMinutoNM roda os quatro pontos do MinutoNM; a minuta e a pesquisa profunda pelo caso de uso do job.
func doMinutoNM(t *testing.T, d dependencias, quem sessao.Identidade) {
	t.Helper()
	arquivos, err := minutas.NovoArquivos(d.pool, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fila, err := river.NewClient(riverpgxv5.New(d.pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	m := minutas.New(d.pool, d.m.modelo, arquivos)
	m.LigarFila(fila)
	m.LigarPesquisaProfunda(minutas.BuscasPesquisa{Nomes: buscasPesquisa(d.cfg, d.pool, nil).Nomes})
	pede := minutas.Quem{TenantID: quem.TenantID, UsuarioID: quem.UsuarioID}
	if _, err := m.BuscarJurisprudencia(t.Context(), pede, minutas.BuscaJuris{Tema: "prescrição da dívida de quiteria quixaba"}, minutas.Gasto{}); err != nil {
		t.Fatal("jurisprudência:", err)
	}
	if r, err := m.BuscarNatJus(t.Context(), pede, "dupilumabe para quiteria quixaba"); err != nil || !strings.Contains(r.Resumo, comONome) {
		t.Fatal("e-NatJus:", r.Resumo, err)
	}
	contato, chave := pgtype.UUID{}, pgtype.UUID{Bytes: [16]byte{7}, Valid: true}
	if err := d.pool.QueryRow(t.Context(), `INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', '5511900000000', 'Contato') RETURNING id`,
		quem.TenantID).Scan(&contato); err != nil {
		t.Fatal(err)
	}
	mi, err := m.Pedir(t.Context(), minutas.Pedido{TenantID: quem.TenantID, ContatoID: contato, Titulo: "Análise", Instrucao: "Analise o caso", Chave: chave,
		CriadaPor: quem.UsuarioID, Modo: "analise", PesquisaWeb: true, DocumentoIDs: []pgtype.UUID{}})
	if err != nil {
		t.Fatal("pedir minuta:", err)
	}
	if err := m.Gerar(t.Context(), quem.TenantID, uuidDe(t, mi.ID)); err != nil {
		t.Fatal("minuta:", err)
	}
	pp, err := m.PedirPesquisa(t.Context(), minutas.PedidoPesquisa{Quem: pede, Pergunta: "qual é o prazo para cobrar a dívida de quiteria quixaba?", Chave: chave})
	if err != nil {
		t.Fatal("pedir pesquisa profunda:", err)
	}
	if err := m.Pesquisar(t.Context(), quem.TenantID, uuidDe(t, pp.ID)); err != nil {
		t.Fatal("pesquisa profunda:", err)
	}
}

func uuidDe(t *testing.T, texto string) (id pgtype.UUID) {
	t.Helper()
	if err := id.Scan(texto); err != nil {
		t.Fatal(err)
	}
	return id
}

// O MinutoNM montado como no servir, ainda sem chave: o provedor recusa sem ir à rede, e a tentativa fica gravada.
func TestPesquisas_OModeloMontadoPassaPeloRegistro(t *testing.T) {
	d, quem := cacoMontado(t, nil)
	_, err := d.m.minutas.BuscarNatJus(t.Context(), minutas.Quem{TenantID: quem.TenantID, UsuarioID: quem.UsuarioID}, "dupilumabe")
	if _, fora := errors.AsType[minutas.ErrIAFora](err); !fora {
		t.Fatalf("erro = %v, quer o da IA fora", err)
	}
	var resultado string
	if err := d.pool.QueryRow(t.Context(), `SELECT resultado FROM pesquisas_web_documentos WHERE tenant_id = $1 AND onde = 'e-NatJus'`, quem.TenantID).Scan(&resultado); err != nil || resultado != pesquisas.Falhou {
		t.Errorf("resultado = %q, %v; quer %s", resultado, err, pesquisas.Falhou)
	}
}
