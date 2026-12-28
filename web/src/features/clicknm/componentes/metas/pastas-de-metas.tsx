import { cn } from "cn";
import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import {
  useApagarPastaDeMetas,
  useCriarPastaDeMetas,
  usePastasDeMetas,
  useRenomearPastaDeMetas,
  type PastaDeMetas,
} from "../../api/metas";
import { ErroPerto, mensagemDoErro } from "../erro-perto";
import { BOTAO_PEQUENO, CAMPO } from "./partes";

export type Escolha = { tipo: "todas" } | { tipo: "sem" } | { tipo: "pasta"; id: string };

interface Props {
  escolha: Escolha;
  aoEscolher: (escolha: Escolha) => void;
  // renomear e apagar pasta é do gestor e do admin (o atendente leva 403)
  podeGerir: boolean;
}

const ITEM = "flex h-8 min-w-0 flex-1 items-center truncate rounded-md px-2 text-left";

function ehEscolhida(escolha: Escolha, alvo: Escolha) {
  if (escolha.tipo !== alvo.tipo) return false;
  return escolha.tipo !== "pasta" || (alvo.tipo === "pasta" && alvo.id === escolha.id);
}

// pastas à esquerda; apagar a pasta solta as metas (ficam sem pasta)
export function PastasDeMetas(p: Props) {
  const pastas = usePastasDeMetas();
  return (
    <nav aria-label="Pastas de metas" className="flex w-56 shrink-0 flex-col gap-2 text-[13px]">
      <ul className="flex flex-col">
        <ItemFixo {...p} alvo={{ tipo: "todas" }} nome="Todas as metas" />
        <ItemFixo {...p} alvo={{ tipo: "sem" }} nome="Sem pasta" />
      </ul>
      <ListaDasPastas {...p} pastas={pastas} />
      <NovaPasta />
    </nav>
  );
}

function ListaDasPastas(p: Props & { pastas: ReturnType<typeof usePastasDeMetas> }) {
  const { pastas } = p;
  if (pastas.isPending) {
    return (
      <Carregando rotulo="Carregando as pastas">
        <Esqueleto className="h-8" />
        <Esqueleto className="mt-1 h-8" />
      </Carregando>
    );
  }
  if (pastas.isLoadingError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar as pastas."
        aoTentar={() => void pastas.refetch()}
      />
    );
  }
  return (
    <ul className="flex flex-col border-t pt-2">
      {pastas.data.map((pasta) => (
        <LinhaDaPasta key={`${pasta.id}:${pasta.nome}`} {...p} pasta={pasta} />
      ))}
    </ul>
  );
}

function ItemFixo(p: Props & { alvo: Escolha; nome: string }) {
  const escolhida = ehEscolhida(p.escolha, p.alvo);
  return (
    <li>
      <button
        type="button"
        aria-current={escolhida ? "page" : undefined}
        onClick={() => p.aoEscolher(p.alvo)}
        className={cn(ITEM, "w-full hover:bg-pairar", escolhida && "bg-muted font-medium")}
      >
        {p.nome}
      </button>
    </li>
  );
}

function LinhaDaPasta(p: Props & { pasta: PastaDeMetas }) {
  const { pasta } = p;
  const [renomeando, setRenomeando] = useState(false);
  const apagar = useApagarPastaDeMetas();
  const alvo: Escolha = { tipo: "pasta", id: pasta.id };
  const escolhida = ehEscolhida(p.escolha, alvo);
  if (renomeando) return <RenomearPasta pasta={pasta} aoFechar={() => setRenomeando(false)} />;
  const soltar = () =>
    apagar.mutate(pasta.id, { onSuccess: () => escolhida && p.aoEscolher({ tipo: "todas" }) });
  return (
    <li className="flex flex-col">
      <div
        className={cn(
          "group flex items-center rounded-md hover:bg-pairar",
          escolhida && "bg-muted",
        )}
      >
        <button
          type="button"
          aria-current={escolhida ? "page" : undefined}
          onClick={() => p.aoEscolher(alvo)}
          className={cn(ITEM, escolhida && "font-medium")}
        >
          {pasta.nome}
        </button>
        {p.podeGerir && (
          <AcoesDaPasta
            nome={pasta.nome}
            aoRenomear={() => setRenomeando(true)}
            aoApagar={soltar}
          />
        )}
      </div>
      <ErroPerto texto={mensagemDoErro(apagar.error)} />
    </li>
  );
}

function AcoesDaPasta(p: { nome: string; aoRenomear: () => void; aoApagar: () => void }) {
  return (
    <span className="flex gap-1 pr-1 text-xs text-muted-foreground">
      <button type="button" aria-label={`Renomear ${p.nome}`} onClick={p.aoRenomear}>
        Renomear
      </button>
      <button type="button" aria-label={`Apagar ${p.nome}`} onClick={p.aoApagar}>
        Apagar
      </button>
    </span>
  );
}

function RenomearPasta(p: { pasta: PastaDeMetas; aoFechar: () => void }) {
  const [nome, setNome] = useState(p.pasta.nome);
  const renomear = useRenomearPastaDeMetas();
  const enviar = (e: FormEvent) => {
    e.preventDefault();
    const limpo = nome.trim();
    if (limpo === "" || limpo === p.pasta.nome) return p.aoFechar();
    renomear.mutate({ id: p.pasta.id, nome: limpo }, { onSuccess: p.aoFechar });
  };
  return (
    <li>
      <form onSubmit={enviar} className="flex flex-col gap-1">
        <input
          aria-label={`Novo nome de ${p.pasta.nome}`}
          value={nome}
          maxLength={80}
          onChange={(e) => setNome(e.target.value)}
          className={CAMPO}
        />
        <div className="flex gap-1">
          <Button type="submit" className={BOTAO_PEQUENO} disabled={renomear.isPending}>
            Gravar nome
          </Button>
          <Button variante="fantasma" className={BOTAO_PEQUENO} onClick={p.aoFechar}>
            Cancelar
          </Button>
        </div>
        <ErroPerto texto={mensagemDoErro(renomear.error)} />
      </form>
    </li>
  );
}

function NovaPasta() {
  const [nome, setNome] = useState("");
  const criar = useCriarPastaDeMetas();
  const enviar = (e: FormEvent) => {
    e.preventDefault();
    const limpo = nome.trim();
    if (limpo === "") return;
    criar.mutate(limpo, { onSuccess: () => setNome("") });
  };
  return (
    <form onSubmit={enviar} className="flex flex-col gap-1 border-t pt-2">
      <input
        aria-label="Nome da pasta nova"
        value={nome}
        maxLength={80}
        placeholder="Nome da pasta"
        onChange={(e) => setNome(e.target.value)}
        className={CAMPO}
      />
      <Button
        type="submit"
        variante="contorno"
        className={BOTAO_PEQUENO}
        disabled={criar.isPending}
      >
        Criar pasta
      </Button>
      <ErroPerto texto={mensagemDoErro(criar.error)} />
    </form>
  );
}
