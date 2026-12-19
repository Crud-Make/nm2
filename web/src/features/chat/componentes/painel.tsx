import { useState } from "react";

import { Button } from "@/ui/button";

import { useEquipe, type ConversaChat } from "../api/chat";
import {
  useAdicionarParticipantes,
  useArquivar,
  useParticipantes,
  useSair,
  useSilenciar,
} from "../api/painel";
import { textoDoErro } from "../formatacao";
import { pessoasDaEquipe, type Pessoa } from "../pessoas";
import { ArquivosEnviados } from "./arquivos-enviados";
import { TrocarCapa } from "./capa";

const DATA = new Intl.DateTimeFormat("pt-BR", {
  timeZone: "America/Sao_Paulo",
  day: "2-digit",
  month: "2-digit",
  year: "numeric",
});

function Erro({ erro, reserva }: { erro: unknown; reserva: string }) {
  if (erro === null) return null;
  return (
    <p role="alert" className="text-xs text-destructive">
      {textoDoErro(erro, reserva)}
    </p>
  );
}

function Marcar(p: {
  pessoas: Pessoa[];
  marcados: string[];
  aoAlternar: (id: string) => void;
}) {
  return (
    <ul className="max-h-40 space-y-1 overflow-y-auto">
      {p.pessoas.map((pessoa) => (
        <li key={pessoa.id}>
          <label className="flex items-center gap-2 text-sm">
            <input
              type="checkbox"
              checked={p.marcados.includes(pessoa.id)}
              onChange={() => p.aoAlternar(pessoa.id)}
            />
            {pessoa.nome}
          </label>
        </li>
      ))}
    </ul>
  );
}

function Adicionar({ id, euId }: { id: string; euId: string }) {
  const equipe = useEquipe();
  const atuais = useParticipantes(id);
  const adicionar = useAdicionarParticipantes(id);
  const [marcados, setMarcados] = useState<string[]>([]);
  if (equipe.isPending || atuais.isPending)
    return <p className="text-xs text-muted-foreground">Carregando equipe</p>;
  if (equipe.isError) {
    return (
      <Erro erro={equipe.error} reserva="Não foi possível carregar a equipe." />
    );
  }
  // O erro da lista já aparece em Participantes; sem ela não dá para saber quem falta.
  if (atuais.isError) return null;
  const naConversa = atuais.data.map((pessoa) => pessoa.usuarioId);
  const candidatos = pessoasDaEquipe(equipe.data, euId).filter(
    (p) => !naConversa.includes(p.id),
  );
  const alternar = (pid: string) =>
    setMarcados((m) =>
      m.includes(pid) ? m.filter((x) => x !== pid) : [...m, pid],
    );
  const enviar = () =>
    adicionar.mutate(marcados, { onSuccess: () => setMarcados([]) });
  return (
    <div className="space-y-2">
      <h3 className="text-xs font-medium text-muted-foreground">
        Adicionar participantes
      </h3>
      {candidatos.length === 0 ? (
        <p className="text-xs text-muted-foreground">
          Toda a equipe já está na conversa.
        </p>
      ) : (
        <Marcar
          pessoas={candidatos}
          marcados={marcados}
          aoAlternar={alternar}
        />
      )}
      <Erro
        erro={adicionar.error}
        reserva="Não foi possível adicionar. Tente de novo."
      />
      {adicionar.isSuccess && (
        <p className="text-xs text-muted-foreground">
          Participantes adicionados
        </p>
      )}
      <Button
        variante="contorno"
        className="h-8 w-full text-xs"
        disabled={marcados.length === 0 || adicionar.isPending}
        onClick={enviar}
      >
        Adicionar participantes
      </Button>
    </div>
  );
}

function Silenciar({ conversa }: { conversa: ConversaChat }) {
  const [silenciado, setSilenciado] = useState(conversa.silenciado);
  const silenciar = useSilenciar(conversa.id);
  const trocar = () =>
    silenciar.mutate(!silenciado, {
      onSuccess: () => setSilenciado(!silenciado),
    });
  return (
    <div className="space-y-1">
      <Button
        variante="contorno"
        className="h-8 w-full text-xs"
        aria-pressed={silenciado}
        disabled={silenciar.isPending}
        onClick={trocar}
      >
        {silenciado ? "Tirar o silêncio" : "Silenciar conversa"}
      </Button>
      <Erro
        erro={silenciar.error}
        reserva="Não foi possível gravar. Tente de novo."
      />
    </div>
  );
}

function Saidas({ id, aoFechar }: { id: string; aoFechar: () => void }) {
  const arquivar = useArquivar(id);
  const sair = useSair(id);
  const ocupado = arquivar.isPending || sair.isPending;
  return (
    <div className="space-y-2 border-t pt-3">
      <Button
        variante="contorno"
        className="h-8 w-full text-xs"
        disabled={ocupado}
        onClick={() => arquivar.mutate(undefined, { onSuccess: aoFechar })}
      >
        Arquivar conversa
      </Button>
      <Erro
        erro={arquivar.error}
        reserva="Não foi possível arquivar. Tente de novo."
      />
      <Button
        variante="contorno"
        className="h-8 w-full text-xs text-destructive"
        disabled={ocupado}
        onClick={() => sair.mutate(undefined, { onSuccess: aoFechar })}
      >
        Sair da conversa
      </Button>
      <Erro erro={sair.error} reserva="Não foi possível sair. Tente de novo." />
    </div>
  );
}

function Participantes({ id }: { id: string }) {
  const lista = useParticipantes(id);
  if (lista.isPending) {
    return (
      <p role="status" className="text-xs text-muted-foreground">
        Carregando participantes
      </p>
    );
  }
  if (lista.isError) {
    return (
      <Erro
        erro={lista.error}
        reserva="Não foi possível carregar os participantes."
      />
    );
  }
  if (lista.data.length === 0) {
    return (
      <p className="text-xs text-muted-foreground">
        Ninguém na conversa ainda.
      </p>
    );
  }
  return (
    <ul aria-label="Participantes" className="space-y-1">
      {lista.data.map((pessoa) => (
        <li key={pessoa.usuarioId} className="flex justify-between text-sm">
          <span>{pessoa.nome}</span>
          {pessoa.admin && (
            <span className="text-xs text-muted-foreground">admin</span>
          )}
        </li>
      ))}
    </ul>
  );
}

// Painel da conversa aberta (spec 041, itens 17 a 21).
export function Painel(p: {
  conversa: ConversaChat;
  euId: string;
  aoFechar: () => void;
}) {
  const { conversa } = p;
  return (
    <aside
      aria-label="Detalhes da conversa"
      className="w-full space-y-4 overflow-y-auto border-l p-4 md:w-72"
    >
      {conversa.tipo !== "direta" && <TrocarCapa conversa={conversa} />}
      {conversa.descricao && <p className="text-sm">{conversa.descricao}</p>}
      {conversa.encerraEm && (
        <p className="text-xs text-muted-foreground">
          Encerra em{" "}
          <span className="tabular-nums">
            {DATA.format(new Date(conversa.encerraEm))}
          </span>
        </p>
      )}
      <Participantes id={conversa.id} />
      {conversa.tipo !== "direta" && (
        <Adicionar id={conversa.id} euId={p.euId} />
      )}
      <ArquivosEnviados id={conversa.id} />
      <Silenciar conversa={conversa} />
      <Saidas id={conversa.id} aoFechar={p.aoFechar} />
    </aside>
  );
}
