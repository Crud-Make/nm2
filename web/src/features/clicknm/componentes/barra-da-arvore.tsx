import { cn } from "cn";

import type { Espaco, Lista, No, Pasta } from "../api/tipos";
import { ehPastaDeSprints } from "../sprints";
import type { Acao } from "./acoes";
import type { Aberto } from "./no-aberto";
import { MenuDoNo } from "./menu-do-no";
import { Acionar, Cabecalho, LinhaDaLista } from "./partes-da-arvore";
import { useArrasto } from "./use-arrasto";

interface Props {
  espacos: Espaco[];
  aberto: Aberto | undefined;
  podeConfigurar: boolean;
  aoAbrir: (aberto: Aberto) => void;
  aoAgir: (acao: Acao) => void;
  // navega para /clicknm/importar; sem ele o botão não aparece
  aoImportar: (() => void) | undefined;
  // a Folha de horas (055-G) mora na rota /clicknm/folha
  aoAbrirFolha: (() => void) | undefined;
  folhaAberta: boolean;
  // as Metas (055-H) moram na rota /clicknm/metas
  aoAbrirMetas: (() => void) | undefined;
  metasAbertas: boolean;
  // leva às regras de tarefa (/automacoes?alvo=tarefa, 055-E3); sem ele o item não aparece
  aoAbrirAutomacoes?: () => void;
  // a árvore só pede os nós arquivados quando a pessoa marca (055-A2)
  arquivados: boolean;
  aoMostrarArquivados: (mostrar: boolean) => void;
}

type Arrastar = ReturnType<typeof useArrasto>;

const ITEM_DO_ATALHO =
  "flex h-8 w-full items-center rounded-md px-2 text-left text-texto-2 hover:bg-pairar";

export function BarraDaArvore(p: Props) {
  const arrastar = useArrasto(p.podeConfigurar);
  const ids = p.espacos.map((e) => e.id);
  return (
    <nav aria-label="Espaços" className="flex flex-col gap-3 text-[13px]">
      <ul className="flex flex-col">
        <Atalho {...p} tipo="tudo" nome="Todas as tarefas" />
        <Atalho {...p} tipo="minhas" nome="Minhas tarefas" />
        <AtalhoDeRota nome="Folha de horas" aoAbrir={p.aoAbrirFolha} aberta={p.folhaAberta} />
        <AtalhoDeRota nome="Metas" aoAbrir={p.aoAbrirMetas} aberta={p.metasAbertas} />
      </ul>
      {p.espacos.map((espaco) => (
        <BlocoDoEspaco {...p} key={espaco.id} espaco={espaco} irmaos={ids} arrastar={arrastar} />
      ))}
      <label className="flex h-7 items-center gap-2 px-2 text-xs text-muted-foreground">
        <input
          type="checkbox"
          checked={p.arquivados}
          onChange={(e) => p.aoMostrarArquivados(e.target.checked)}
        />
        Mostrar arquivados
      </label>
      {p.podeConfigurar && <AcoesDoGestor {...p} />}
    </nav>
  );
}

const BOTAO_DO_GESTOR =
  "h-7 rounded-md px-2 text-left text-xs text-muted-foreground hover:bg-pairar hover:text-foreground";

function AcoesDoGestor(p: Props) {
  return (
    <div className="flex flex-col">
      <Acionar rotulo="Criar espaço" aoClicar={() => p.aoAgir({ tipo: "novo-espaco" })} />
      <button type="button" onClick={() => p.aoAgir({ tipo: "tipos" })} className={BOTAO_DO_GESTOR}>
        Tipos de tarefa
      </button>
      <button
        type="button"
        onClick={() => p.aoAgir({ tipo: "campos" })}
        className={BOTAO_DO_GESTOR}
      >
        Campos
      </button>
      <button
        type="button"
        onClick={() => p.aoAgir({ tipo: "lixeira" })}
        className={BOTAO_DO_GESTOR}
      >
        Lixeira
      </button>
      {p.aoImportar !== undefined && (
        <button type="button" onClick={p.aoImportar} className={BOTAO_DO_GESTOR}>
          Importar do ClickUp
        </button>
      )}
      {p.aoAbrirAutomacoes !== undefined && (
        <button type="button" onClick={p.aoAbrirAutomacoes} className={BOTAO_DO_GESTOR}>
          Automações
        </button>
      )}
    </div>
  );
}

function BlocoDoEspaco(p: Props & { espaco: Espaco; irmaos: string[]; arrastar: Arrastar }) {
  const { espaco } = p;
  const pastas = espaco.pastas.map((x) => x.id);
  const no = { tipo: "espaco" as const, espaco };
  return (
    <section aria-label={espaco.nome} {...p.arrastar("espaco", espaco.id, p.irmaos)}>
      <Cabecalho
        nome={espaco.nome}
        cor={espaco.cor}
        privado={espaco.privado}
        arquivado={Boolean(espaco.arquivadoEm)}
        aberto={ehAberto(p.aberto, "espaco", espaco.id)}
        aoAbrir={() => p.aoAbrir({ tipo: "espaco", id: espaco.id })}
        podeConfigurar={p.podeConfigurar}
        aoEditar={() => p.aoAgir({ tipo: "editar", no })}
        aoStatus={() => p.aoAgir({ tipo: "status", no })}
        aoTags={() => p.aoAgir({ tipo: "tags", espaco })}
        aoSprints={ativarSprints(espaco, p.aoAgir)}
        menu={menuDe(p, no)}
      />
      <ul className="ml-2 flex flex-col">
        {espaco.pastas.map((pasta) => (
          <ItemDaPasta {...p} key={pasta.id} pasta={pasta} irmaos={pastas} />
        ))}
        <Listas listas={espaco.listas} {...p} />
      </ul>
      {p.podeConfigurar && <CriarNoEspaco espacoId={espaco.id} aoAgir={p.aoAgir} />}
    </section>
  );
}

function CriarNoEspaco({ espacoId, aoAgir }: { espacoId: string; aoAgir: (acao: Acao) => void }) {
  return (
    <div className="ml-2 flex gap-1">
      <Acionar rotulo="Criar pasta" aoClicar={() => aoAgir({ tipo: "nova-pasta", espacoId })} />
      <Acionar rotulo="Criar lista" aoClicar={() => aoAgir({ tipo: "nova-lista", espacoId })} />
    </div>
  );
}

function ItemDaPasta(p: Props & { pasta: Pasta; irmaos: string[]; arrastar: Arrastar }) {
  const { pasta } = p;
  const no = { tipo: "pasta" as const, pasta };
  return (
    <li {...p.arrastar("pasta", pasta.id, p.irmaos)}>
      <Cabecalho
        nome={pasta.nome}
        cor={pasta.cor}
        privado={false}
        arquivado={Boolean(pasta.arquivadoEm)}
        aberto={ehAberto(p.aberto, "pasta", pasta.id)}
        aoAbrir={() => p.aoAbrir({ tipo: "pasta", id: pasta.id })}
        podeConfigurar={p.podeConfigurar}
        aoEditar={() => p.aoAgir({ tipo: "editar", no })}
        aoStatus={() => p.aoAgir({ tipo: "status", no })}
        aoSprints={configurarSprints(pasta, p.aoAgir)}
        menu={menuDe(p, no)}
      />
      <ul className="ml-3 flex flex-col">
        <Listas listas={pasta.listas} {...p} />
      </ul>
      {p.podeConfigurar && (
        <div className="ml-3">
          <Acionar
            rotulo="Criar lista"
            aoClicar={() =>
              p.aoAgir({
                tipo: "nova-lista",
                espacoId: pasta.espacoId,
                pastaId: pasta.id,
              })
            }
          />
        </div>
      )}
    </li>
  );
}

function Listas(p: Props & { listas: Lista[]; arrastar: Arrastar }) {
  const ids = p.listas.map((l) => l.id);
  return p.listas.map((lista) => (
    <LinhaDaLista
      key={lista.id}
      lista={lista}
      aberta={ehAberto(p.aberto, "lista", lista.id)}
      arraste={p.arrastar("lista", lista.id, ids)}
      aoAbrir={() => p.aoAbrir({ tipo: "lista", id: lista.id })}
      menu={menuDe(p, { tipo: "lista", lista })}
    />
  ));
}

// o menu Mais (arquivar, apagar, duplicar, template, funções) é só de quem configura
function menuDe(p: Props, no: No) {
  return p.podeConfigurar ? <MenuDoNo no={no} aoAgir={p.aoAgir} /> : undefined;
}

// "Ativar Sprints" some quando o espaço já tem a pasta de sprints, que leva "Sprints" (055-J)
function ativarSprints(espaco: Espaco, aoAgir: (acao: Acao) => void) {
  if (espaco.pastas.some(ehPastaDeSprints)) return undefined;
  return { rotulo: "Ativar Sprints", aoClicar: () => aoAgir({ tipo: "ativar-sprints", espaco }) };
}

function configurarSprints(pasta: Pasta, aoAgir: (acao: Acao) => void) {
  if (!ehPastaDeSprints(pasta)) return undefined;
  return { rotulo: "Sprints", aoClicar: () => aoAgir({ tipo: "sprints", pasta }) };
}

function ehAberto(aberto: Aberto | undefined, tipo: Aberto["tipo"], id?: string) {
  if (aberto?.tipo !== tipo) return false;
  return !("id" in aberto) || aberto.id === id;
}

function Atalho(p: Props & { tipo: "tudo" | "minhas"; nome: string }) {
  const aberta = !p.folhaAberta && !p.metasAbertas && ehAberto(p.aberto, p.tipo);
  return (
    <li>
      <button
        type="button"
        onClick={() => p.aoAbrir({ tipo: p.tipo })}
        aria-current={aberta ? "page" : undefined}
        className={cn(ITEM_DO_ATALHO, aberta && "bg-muted font-medium text-foreground")}
      >
        {p.nome}
      </button>
    </li>
  );
}

// atalho que leva a uma rota própria (Folha de horas, Metas); sem aoAbrir não aparece
function AtalhoDeRota(p: { nome: string; aoAbrir: (() => void) | undefined; aberta: boolean }) {
  if (p.aoAbrir === undefined) return null;
  return (
    <li>
      <button
        type="button"
        onClick={p.aoAbrir}
        aria-current={p.aberta ? "page" : undefined}
        className={cn(ITEM_DO_ATALHO, p.aberta && "bg-muted font-medium text-foreground")}
      >
        {p.nome}
      </button>
    </li>
  );
}
