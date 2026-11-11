export const meta = {
  name: 'feature-pequena',
  description: 'Pedido pequeno do Thiago: divide por arquivo, agentes em paralelo, junta, QA de código e visual',
  whenToUse: 'Ajuste ou feature pequena de tela/back do NM 2.0 já registrada na spec com as palavras do Thiago',
  phases: [
    { title: 'Dividir', detail: 'partes com arquivos separados e interface fixada' },
    { title: 'Construir', detail: 'agente-banco, agente-back ou agente-front por parte, cada um no próprio worktree' },
    { title: 'Juntar', detail: 'merge no branch da feature, lint, tipos, testes, build' },
    { title: 'Conferir', detail: 'agente-qa lê o resultado do Juntar; QA visual só com servidor logado' },
    { title: 'Corrigir', detail: 'uma volta de correção; a reconferência olha só o corrigido' },
  ],
}

// args: { pedido, spec, repo, integrado, base, servidor? }
//   pedido: as palavras do Thiago; spec: caminho da spec (já com o pedido registrado)
//   repo: checkout principal (ex.: ~/Documents/nm2/nm2)
//   integrado: worktree do branch da feature
//   base: branch da feature (ex.: feat/caixa)
//   servidor: URL do front do branch integrado, já logado; sem ela o QA visual não roda
const A = args
const faltando = ['pedido', 'spec', 'repo', 'integrado', 'base'].filter((k) => !A || typeof A !== 'object' || !A[k])
if (faltando.length) throw new Error(`args sem ${faltando.join(', ')}: passe um objeto, não um texto`)
const REGRAS = `Regras que valem sempre (leia no worktree): AGENTS.md, .claude/rules/ (produto, front, go, api, banco), .interface-design/system.md para tela. Proibido: texto ou selo "IA" visível; dado inventado no banco; mexer em arquivo fora da sua parte. Código clean, nomes em português como o repo. Commits terminam com "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>". Sem push, sem PR.`
// as partes testam só o que é delas; a suíte do que mudou roda uma vez, no Juntar
const VALIDAR_PARTE = `back/: go build ./... e go test só dos pacotes que você mexeu; web/: pnpm -s tipos e pnpm -s vitest run só dos seus arquivos de teste. Lint completo fica para a integração.`
const VALIDAR = `back/: go build, go vet, go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.14.0 run ./... e go test dos pacotes afetados; web/: pnpm -s lint, tipos, test, build e python3 -I ../scripts/unslop-scan.py src (sem achado alto); bash scripts/limite-linhas.sh.`

const PARTES = {
  type: 'object',
  properties: {
    interface: { type: 'string', description: 'contratos fixados entre as partes (assinaturas, props, tokens)' },
    partes: {
      type: 'array',
      maxItems: 4,
      items: {
        type: 'object',
        properties: {
          nome: { type: 'string', description: 'curto, kebab-case' },
          papel: { type: 'string', enum: ['banco', 'back', 'front'] },
          arquivos: { type: 'array', items: { type: 'string' } },
          brief: { type: 'string' },
          pronto: { type: 'string', description: 'critério de conclusão verificável' },
        },
        required: ['nome', 'papel', 'arquivos', 'brief', 'pronto'],
      },
    },
  },
  required: ['interface', 'partes'],
}
const ENTREGA = {
  type: 'object',
  properties: { branch: { type: 'string' }, commits: { type: 'array', items: { type: 'string' } }, verde: { type: 'boolean' }, validacao: { type: 'string', description: 'cada comando rodado e o resultado (ok ou o erro)' }, notas: { type: 'string' } },
  required: ['branch', 'verde', 'notas'],
}
const VEREDITO = {
  type: 'object',
  properties: {
    aprovado: { type: 'boolean' },
    falhas: { type: 'array', items: { type: 'object', properties: { onde: { type: 'string' }, problema: { type: 'string' } }, required: ['onde', 'problema'] } },
  },
  required: ['aprovado', 'falhas'],
}

phase('Dividir')
const plano = await agent(
  `Você é o coordenador técnico do NM 2.0. Pedido do Thiago: "${A.pedido}". Spec: ${A.spec} (no worktree ${A.integrado}).
Leia a spec, o código afetado e o .interface-design/system.md em ${A.integrado}. Divida em 1 a 4 partes que possam rodar EM PARALELO
sem tocar no mesmo arquivo (contrato/openapi.yaml e estilos.css ficam com UMA parte só). Rota nova vai num back/cmd/nm/rotas_<modulo>.go
(e o teste num rotas_<modulo>_test.go do pacote servidor), nunca no main.go, contrato_test.go ou sqlc.yaml: a trava do núcleo reprova (decisão 020).
Fixe antes, em "interface", tudo que uma parte usa da outra (assinatura, props, nomes de token), para ninguém esperar ninguém.
Cada brief deve caber em ~10 minutos de trabalho. Não invente escopo além do pedido. Não edite nada.`,
  { phase: 'Dividir', schema: PARTES, effort: 'low' },
)

const vistos = new Set()
const partes = plano.partes.filter((p) => {
  const repetido = p.arquivos.some((f) => vistos.has(f))
  p.arquivos.forEach((f) => vistos.add(f))
  if (repetido) log(`parte ${p.nome} descartada: arquivo repetido com outra parte`)
  return !repetido
})
log(`${partes.length} parte(s): ${partes.map((p) => p.nome).join(', ')}`)

phase('Construir')
const entregas = await parallel(partes.map((p) => () => agent(
  `Crie seu worktree: git -C ${A.repo} worktree add ../nm2-wf-${p.nome} -b wf/${p.nome} ${A.base} (se existir, reuse). Trabalhe SÓ nele.
Front: rode pnpm install --frozen-lockfile --prefer-offline em web/ se faltar node_modules; NÃO rode pnpm dev (a porta 5173 é do Thiago).
Pedido do Thiago: "${A.pedido}". Sua parte: ${p.brief}
Seus arquivos (só estes): ${p.arquivos.join(', ')}.
Interface fixada com as outras partes: ${plano.interface}
As partes rodam ao mesmo tempo e não se falam: não espere aviso de outro agente; a interface acima é o combinado.
Pronto quando: ${p.pronto}. Valide: ${VALIDAR_PARTE}
${REGRAS}`,
  { phase: 'Construir', label: `construir:${p.nome}`, schema: ENTREGA, agentType: `agente-${p.papel}` },
)))
const prontas = entregas.filter(Boolean)
const falharam = partes.filter((_, i) => !entregas[i] || !entregas[i].verde).map((p) => p.nome)
if (falharam.length) log(`partes sem verde: ${falharam.join(', ')}`)

phase('Juntar')
const juntou = await agent(
  `No worktree ${A.integrado} (branch ${A.base}), faça git merge --no-edit de: ${prontas.map((e) => e.branch).join(', ')}.
Conflito: resolva respeitando a interface fixada (${plano.interface}); se não der, pare e explique.
Ligue o que ficou provisório entre as partes. Rode o que mudou: ${VALIDAR}
(banco de teste: TEST_DATABASE_URL=postgres://nm:nm-local@localhost:5432/nm_teste_wf?sslmode=disable, crie com docker exec nm2-postgres-1 psql -U nm -d nm -c "CREATE DATABASE nm_teste_wf" se faltar).
Em "validacao", liste cada comando e o resultado: o QA usa isso no lugar de rodar de novo.
Commit da integração e git push. Depois remova os worktrees ../nm2-wf-*. ${REGRAS.replace('Sem push, sem PR.', 'Push só do branch da feature; sem PR.')}`,
  { phase: 'Juntar', schema: ENTREGA },
)

const conferir = (soEstas) => parallel([
  () => agent(
    `No worktree ${A.integrado} (branch ${A.base}), confira o diff dos últimos commits contra o pedido "${A.pedido}" e a spec ${A.spec}:
critérios de aceitação, segurança, isolamento de tenant e regressão; texto "IA" visível, dado inventado, contraste e .interface-design/system.md na tela.
NÃO rode de novo lint, tipos, testes nem build: a integração já rodou e o resultado é este: ${juntou?.validacao ?? 'sem registro (então rode só o go test e o pnpm test do que mudou)'}.
${soEstas ? `Reconferência: olhe só se estas falhas foram corrigidas, nada além: ${JSON.stringify(soEstas)}` : ''}`,
    { phase: 'Conferir', label: 'qa:codigo', schema: VEREDITO, agentType: 'agente-qa' },
  ),
  () => {
    if (!A.servidor) {
      log('QA visual pulado: sem servidor do branch logado (args.servidor); o Thiago confere na entrega')
      return null
    }
    return agent(
      `QA visual do NM 2.0: use o Claude in Chrome (mcp__claude-in-chrome__*; abra uma aba nova) em ${A.servidor} (já logado; se cair no login, pare e relate).
Confira o pedido "${A.pedido}" na tela real: tema claro e escuro (menu da bolinha de perfil), filtro WhatsApp e Instagram, uma conversa aberta e largura de celular (resize 400x800, depois volte a 1400x800).
${soEstas ? `Reconferência: olhe só estas falhas: ${JSON.stringify(soEstas)}` : ''}
Relate só o que está quebrado ou diferente do .interface-design/system.md em ${A.integrado}. Não edite código. Feche a aba no fim.`,
      { phase: 'Conferir', label: 'qa:visual', schema: VEREDITO },
    )
  },
])

phase('Conferir')
let vereditos = (await conferir()).filter(Boolean)
let falhas = vereditos.flatMap((v) => v.falhas)

if (falhas.length) {
  phase('Corrigir')
  log(`${falhas.length} falha(s) no QA; uma volta de correção`)
  await agent(
    `No worktree ${A.integrado} (branch ${A.base}), corrija estas falhas do QA, só elas: ${JSON.stringify(falhas)}.
Valide o que mudou, commit e push. ${REGRAS.replace('Sem push, sem PR.', 'Push só do branch da feature; sem PR.')}`,
    { phase: 'Corrigir', label: 'corrigir', schema: ENTREGA },
  )
  vereditos = (await conferir(falhas)).filter(Boolean)
  falhas = vereditos.flatMap((v) => v.falhas)
}

log('Depois: PR, gate-merge, relatório "✅ Feature pronta" e sobe-local para o Thiago testar (skill entregar-feature, passos 7 a 10).')
return {
  partes: partes.map((p) => p.nome),
  partesSemVerde: falharam,
  integracao: juntou,
  aprovado: falhas.length === 0,
  falhasRestantes: falhas,
}
