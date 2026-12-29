import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import {
  useAprovar,
  useParecidos,
  useRecusar,
  type Parecido,
  type Proposta,
} from "../api/propostas";
import { mensagemDoErro } from "../formatacao";

interface Props {
  proposta: Proposta;
  aoFechar: () => void;
}

const CAMPO = "w-full rounded-md border border-input bg-card px-2 py-1.5 text-sm";

export function RevisarProposta({ proposta, aoFechar }: Props) {
  const [recusando, setRecusando] = useState(false);
  return (
    <div className="mt-3 max-w-2xl space-y-3 border-l-2 border-border pl-3">
      {recusando ? (
        <Recusar proposta={proposta} aoVoltar={() => setRecusando(false)} />
      ) : (
        <Aprovar proposta={proposta} aoFechar={aoFechar} aoRecusar={() => setRecusando(true)} />
      )}
    </div>
  );
}

function Aprovar({ proposta: p, aoFechar, aoRecusar }: Props & { aoRecusar: () => void }) {
  const [pergunta, setPergunta] = useState(p.pergunta);
  const [resposta, setResposta] = useState(p.resposta ?? p.respostaSugerida);
  const [valeAte, setValeAte] = useState("");
  const [substitui, setSubstitui] = useState("");
  const aprovar = useAprovar(p.id);
  const id = `proposta-${p.id}`;
  function enviar(evento: FormEvent) {
    evento.preventDefault();
    aprovar.mutate({
      pergunta: pergunta.trim(),
      resposta: resposta.trim(),
      ...(valeAte === "" ? {} : { valeAte }),
      ...(substitui === "" ? {} : { substitui }),
    });
  }
  const vazia = pergunta.trim() === "" || resposta.trim() === "";
  return (
    <form onSubmit={enviar} aria-label={`Revisar: ${p.pergunta}`} className="space-y-3">
      <JaExiste id={p.id} substitui={substitui} aoEscolher={setSubstitui} />
      <div className="space-y-1">
        <Label htmlFor={`${id}-pergunta`}>Pergunta</Label>
        <Input
          id={`${id}-pergunta`}
          value={pergunta}
          maxLength={1000}
          onChange={(e) => setPergunta(e.target.value)}
        />
      </div>
      <div className="space-y-1">
        <Label htmlFor={`${id}-resposta`}>Resposta que o Caco vai dar</Label>
        <textarea
          id={`${id}-resposta`}
          className={CAMPO}
          rows={4}
          value={resposta}
          maxLength={8000}
          onChange={(e) => setResposta(e.target.value)}
        />
      </div>
      <div className="w-fit space-y-1">
        <Label htmlFor={`${id}-data`}>Vale até (opcional)</Label>
        <Input
          id={`${id}-data`}
          type="date"
          value={valeAte}
          onChange={(e) => setValeAte(e.target.value)}
        />
      </div>
      {aprovar.isError && (
        <p role="alert" className="text-sm text-destructive">
          {mensagemDoErro(aprovar.error, "Não foi possível aprovar. Tente de novo.")}
        </p>
      )}
      <div className="flex flex-wrap gap-2">
        <Button type="submit" disabled={vazia || aprovar.isPending}>
          {aprovar.isPending ? "Aprovando…" : "Aprovar para todo o escritório"}
        </Button>
        <Button variante="fantasma" onClick={aoRecusar}>
          {p.estado === "vencida" ? "Não renovar" : "Recusar"}
        </Button>
        <Button variante="fantasma" onClick={aoFechar}>
          Fechar
        </Button>
      </div>
    </form>
  );
}

interface PropsDoJaExiste {
  id: string;
  substitui: string;
  aoEscolher: (pergunta: string) => void;
}

function JaExiste({ id, substitui, aoEscolher }: PropsDoJaExiste) {
  const consulta = useParecidos(id);
  if (consulta.isPending)
    return (
      <Carregando rotulo="Procurando o que já existe">
        <Esqueleto className="h-12 w-full" />
      </Carregando>
    );
  if (consulta.isError)
    return (
      <EstadoErro
        mensagem="Não foi possível procurar o que já existe sobre isto."
        aoTentar={() => void consulta.refetch()}
      />
    );
  if (consulta.data.length === 0)
    return (
      <p className="text-sm text-muted-foreground">A base ainda não tem nada sobre este assunto.</p>
    );
  return (
    <fieldset className="space-y-2">
      <legend className="text-sm font-medium">O que já existe sobre isto</legend>
      <ul className="space-y-2">
        {consulta.data.map((c, i) => (
          <ItemQueJaExiste
            key={`${c.fonte}-${i}`}
            item={c}
            marcado={c.pergunta !== undefined && c.pergunta === substitui}
            aoEscolher={aoEscolher}
          />
        ))}
      </ul>
    </fieldset>
  );
}

function ItemQueJaExiste({
  item,
  marcado,
  aoEscolher,
}: {
  item: Parecido;
  marcado: boolean;
  aoEscolher: (pergunta: string) => void;
}) {
  const { pergunta } = item;
  return (
    <li className="space-y-1 text-sm">
      <p className="text-xs text-muted-foreground">{item.fonte}</p>
      {pergunta !== undefined && <p className="font-medium break-words">{pergunta}</p>}
      <p className="line-clamp-4 break-words whitespace-pre-line">{item.conteudo}</p>
      {pergunta !== undefined && (
        <label className="flex items-center gap-2">
          <input
            type="checkbox"
            checked={marcado}
            onChange={(e) => aoEscolher(e.target.checked ? pergunta : "")}
          />
          É o mesmo assunto: trocar esta pela nova
        </label>
      )}
    </li>
  );
}

function Recusar({ proposta: p, aoVoltar }: { proposta: Proposta; aoVoltar: () => void }) {
  const [motivo, setMotivo] = useState("");
  const recusar = useRecusar(p.id);
  const id = `recusar-${p.id}`;
  const vencida = p.estado === "vencida";
  return (
    <form
      aria-label={`Recusar: ${p.pergunta}`}
      className="space-y-3"
      onSubmit={(e) => {
        e.preventDefault();
        recusar.mutate(motivo.trim());
      }}
    >
      <div className="space-y-1">
        <Label htmlFor={id}>{vencida ? "Por que não renovar?" : "Por que recusar?"}</Label>
        <textarea
          id={id}
          className={CAMPO}
          rows={2}
          value={motivo}
          maxLength={500}
          onChange={(e) => setMotivo(e.target.value)}
        />
        {!vencida && (
          <p className="text-xs text-muted-foreground">O Caco conta o motivo a quem sugeriu.</p>
        )}
      </div>
      {recusar.isError && (
        <p role="alert" className="text-sm text-destructive">
          {mensagemDoErro(recusar.error, "Não foi possível recusar. Tente de novo.")}
        </p>
      )}
      <div className="flex gap-2">
        <Button type="submit" disabled={motivo.trim() === "" || recusar.isPending}>
          {recusar.isPending ? "Enviando…" : vencida ? "Não renovar" : "Recusar proposta"}
        </Button>
        <Button variante="fantasma" onClick={aoVoltar}>
          Voltar
        </Button>
      </div>
    </form>
  );
}
