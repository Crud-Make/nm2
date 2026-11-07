import { cn } from "cn";

import type { Espaco, Lista, Pasta } from "../api/tipos";
import type { Acao } from "./acoes";
import { useArrasto, type PropsDeArraste } from "./use-arrasto";

interface Props {
  espacos: Espaco[];
  listaAberta: string | undefined;
  podeConfigurar: boolean;
  aoAbrirLista: (id: string) => void;
  aoAgir: (acao: Acao) => void;
  // navega para /clicknm/importar; sem ele o botão não aparece
  aoImportar: (() => void) | undefined;
}

type Arrastar = ReturnType<typeof useArrasto>;

export function BarraDaArvore(p: Props) {
  const arrastar = useArrasto(p.podeConfigurar);
  const ids = p.espacos.map((e) => e.id);
  return (
    <nav aria-label="Espaços" className="flex flex-col gap-3 text-[13px]">
      {p.espacos.map((espaco) => (
        <BlocoDoEspaco {...p} key={espaco.id} espaco={espaco} irmaos={ids} arrastar={arrastar} />
      ))}
      {p.podeConfigurar && (
        <div className="flex flex-col">
          <Acionar rotulo="Criar espaço" aoClicar={() => p.aoAgir({ tipo: "novo-espaco" })} />
          <button
            type="button"
            onClick={() => p.aoAgir({ tipo: "tipos" })}
            className="h-7 rounded-md px-2 text-left text-xs text-muted-foreground hover:bg-pairar hover:text-foreground"
          >
            Tipos de tarefa
          </button>
          <button
            type="button"
            onClick={() => p.aoAgir({ tipo: "campos" })}
            className="h-7 rounded-md px-2 text-left text-xs text-muted-foreground hover:bg-pairar hover:text-foreground"
          >
            Campos
          </button>
          {p.aoImportar !== undefined && (
            <button
              type="button"
              onClick={p.aoImportar}
              className="h-7 rounded-md px-2 text-left text-xs text-muted-foreground hover:bg-pairar hover:text-foreground"
            >
              Importar do ClickUp
            </button>
          )}
        </div>
      )}
    </nav>
  );
}

function BlocoDoEspaco(p: Props & { espaco: Espaco; irmaos: string[]; arrastar: Arrastar }) {
  const { espaco } = p;
  const pastas = espaco.pastas.map((x) => x.id);
  return (
    <section aria-label={espaco.nome} {...p.arrastar("espaco", espaco.id, p.irmaos)}>
      <Cabecalho
        nome={espaco.nome}
        cor={espaco.cor}
        privado={espaco.privado}
        podeConfigurar={p.podeConfigurar}
        aoEditar={() => p.aoAgir({ tipo: "editar", no: { tipo: "espaco", espaco } })}
        aoStatus={() => p.aoAgir({ tipo: "status", no: { tipo: "espaco", espaco } })}
        aoTags={() => p.aoAgir({ tipo: "tags", espaco })}
      />
      <ul className="ml-2 flex flex-col">
        {espaco.pastas.map((pasta) => (
          <ItemDaPasta {...p} key={pasta.id} pasta={pasta} irmaos={pastas} />
        ))}
        <Listas listas={espaco.listas} {...p} />
      </ul>
      {p.podeConfigurar && (
        <div className="ml-2 flex gap-1">
          <Acionar
            rotulo="Criar pasta"
            aoClicar={() => p.aoAgir({ tipo: "nova-pasta", espacoId: espaco.id })}
          />
          <Acionar
            rotulo="Criar lista"
            aoClicar={() => p.aoAgir({ tipo: "nova-lista", espacoId: espaco.id })}
          />
        </div>
      )}
    </section>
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
        podeConfigurar={p.podeConfigurar}
        aoEditar={() => p.aoAgir({ tipo: "editar", no })}
        aoStatus={() => p.aoAgir({ tipo: "status", no })}
      />
      <ul className="ml-3 flex flex-col">
        <Listas listas={pasta.listas} {...p} />
      </ul>
      {p.podeConfigurar && (
        <div className="ml-3">
          <Acionar
            rotulo="Criar lista"
            aoClicar={() =>
              p.aoAgir({ tipo: "nova-lista", espacoId: pasta.espacoId, pastaId: pasta.id })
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
      aberta={lista.id === p.listaAberta}
      arraste={p.arrastar("lista", lista.id, ids)}
      aoAbrir={() => p.aoAbrirLista(lista.id)}
    />
  ));
}

function LinhaDaLista(p: {
  lista: Lista;
  aberta: boolean;
  arraste: PropsDeArraste;
  aoAbrir: () => void;
}) {
  return (
    <li {...p.arraste}>
      <button
        type="button"
        onClick={p.aoAbrir}
        aria-current={p.aberta ? "page" : undefined}
        className={cn(
          "flex h-8 w-full items-center gap-2 rounded-md px-2 text-left text-texto-2 hover:bg-pairar",
          p.aberta && "bg-muted font-medium text-foreground",
        )}
      >
        <span
          aria-hidden
          className="size-2 shrink-0 rounded-full"
          style={{ backgroundColor: p.lista.cor }}
        />
        <span className="min-w-0 flex-1 truncate">{p.lista.nome}</span>
        <span
          className="text-xs text-muted-foreground tabular-nums"
          aria-label={`${p.lista.abertas} abertas`}
        >
          {p.lista.abertas}
        </span>
      </button>
    </li>
  );
}

interface CabecalhoProps {
  nome: string;
  cor: string;
  privado: boolean;
  podeConfigurar: boolean;
  aoEditar: () => void;
  aoStatus: () => void;
  aoTags?: () => void;
}

function Cabecalho(p: CabecalhoProps) {
  return (
    <div className="group flex h-8 items-center gap-2 px-2 font-medium">
      <span
        aria-hidden
        className="size-2.5 shrink-0 rounded-sm"
        style={{ backgroundColor: p.cor }}
      />
      <span className="min-w-0 flex-1 truncate">{p.nome}</span>
      {p.privado && <Cadeado />}
      {p.podeConfigurar && (
        <span className="flex gap-1 text-xs font-normal text-muted-foreground">
          <AcaoDoNo rotulo="Editar" nome={p.nome} aoClicar={p.aoEditar} />
          <AcaoDoNo rotulo="Status" nome={p.nome} aoClicar={p.aoStatus} />
          {p.aoTags !== undefined && <AcaoDoNo rotulo="Tags" nome={p.nome} aoClicar={p.aoTags} />}
        </span>
      )}
    </div>
  );
}

function AcaoDoNo(p: { rotulo: string; nome: string; aoClicar: () => void }) {
  const alvo = p.rotulo === "Editar" ? `Editar ${p.nome}` : `${p.rotulo} de ${p.nome}`;
  return (
    <button type="button" className="hover:text-foreground" onClick={p.aoClicar} aria-label={alvo}>
      {p.rotulo}
    </button>
  );
}

function Cadeado() {
  return (
    <svg
      role="img"
      aria-label="Privado"
      viewBox="0 0 24 24"
      className="size-3.5 text-muted-foreground"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
    >
      <rect x="5" y="11" width="14" height="10" rx="2" />
      <path d="M8 11V7a4 4 0 0 1 8 0v4" />
    </svg>
  );
}

function Acionar({ rotulo, aoClicar }: { rotulo: string; aoClicar: () => void }) {
  return (
    <button
      type="button"
      onClick={aoClicar}
      className="h-7 rounded-md px-2 text-left text-xs text-muted-foreground hover:bg-pairar hover:text-foreground"
    >
      + {rotulo}
    </button>
  );
}
