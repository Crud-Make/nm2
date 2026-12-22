import { cn } from "cn";
import { useState } from "react";

import { Button } from "@/ui/button";

import type { PainelJuridico } from "../api/juridico";
import {
  diaCurto,
  diaEHora,
  diaEmSaoPaulo,
  diasQueFaltam,
  hora,
  textoDoVencimento,
} from "../formatacao";
import { Icone } from "./icones";
import { linkDaTarefa, pendentes, prazosFatais, type Tarefa } from "./pendencias";
import { TarefasPendentes } from "./pendencias-tarefas";
import { Grupo, Quadro, VAZIO } from "./quadro";
import { useSlots } from "./slots";

const LINHA = "flex items-center gap-3 rounded-lg px-2 py-2 hover:bg-pairar";

function plural(n: number, um: string, varios: string): string {
  return `${n} ${n === 1 ? um : varios}`;
}

function detalheDaTarefa(t: Tarefa, admin: boolean): string {
  const partes = [admin ? t.responsavel?.nome : undefined, t.numeroProcesso, t.cliente?.nome];
  return partes.filter((x): x is string => x !== undefined && x !== "").join(" · ");
}

function LinhaDoFatal(p: { tarefa: Tarefa; vencido: boolean; admin: boolean; hoje: string }) {
  const prazo = p.tarefa.prazo ?? "";
  const selo = p.vencido ? "Vencido" : textoDoVencimento(diaEmSaoPaulo(prazo), p.hoje);
  const detalhe = detalheDaTarefa(p.tarefa, p.admin);
  return (
    <li>
      <a href={linkDaTarefa(p.tarefa.tarefaId)} className={LINHA}>
        <span
          className={cn(
            "w-24 shrink-0 rounded-md px-1.5 py-0.5 text-center text-[11px] font-semibold whitespace-nowrap first-letter:uppercase",
            p.vencido ? "bg-destructive/10 text-destructive" : "bg-atencao-fundo text-atencao",
          )}
        >
          {selo}
        </span>
        <span className="min-w-0 flex-1">
          <span className="block truncate text-sm font-medium">{p.tarefa.titulo}</span>
          <span className="block truncate text-xs text-muted-foreground">
            <span className="tabular-nums sm:hidden">{diaEHora(prazo)}</span>
            {detalhe !== "" && <span className="sm:hidden"> · </span>}
            {detalhe}
          </span>
        </span>
        <span className="hidden shrink-0 text-xs text-muted-foreground tabular-nums sm:inline">
          {diaEHora(prazo)}
        </span>
      </a>
    </li>
  );
}

function PrazosFatais(p: { tarefas: readonly Tarefa[]; admin: boolean; hoje: string }) {
  const [agora] = useState(() => new Date());
  const { vencidos, proximos } = prazosFatais(p.tarefas, agora);
  const total = vencidos.length + proximos.length;
  return (
    <Grupo titulo="Prazos fatais" contagem={total}>
      {total === 0 ? (
        <p className={VAZIO}>Nenhum prazo fatal vencido ou nas próximas 48 h.</p>
      ) : (
        <ul>
          {vencidos.map((t) => (
            <LinhaDoFatal key={t.tarefaId} tarefa={t} vencido admin={p.admin} hoje={p.hoje} />
          ))}
          {proximos.map((t) => (
            <LinhaDoFatal
              key={t.tarefaId}
              tarefa={t}
              vencido={false}
              admin={p.admin}
              hoje={p.hoje}
            />
          ))}
        </ul>
      )}
    </Grupo>
  );
}

function LinhaDaAudiencia(p: { id: string; quando: string; titulo?: string; rotulo?: string }) {
  return (
    <li>
      <a href={`/audiencias/${p.id}`} className={LINHA}>
        <span className="coluna-titulo w-24 shrink-0 text-sm font-semibold whitespace-nowrap tabular-nums">
          {p.quando}
        </span>
        <span className="min-w-0 flex-1">
          <span className="block truncate text-sm">{p.titulo ?? "Audiência"}</span>
          {p.rotulo !== undefined && (
            <span className="block truncate text-xs text-muted-foreground">{p.rotulo}</span>
          )}
        </span>
        <Icone nome="seta" className="size-3.5 shrink-0 text-muted-foreground" />
      </a>
    </li>
  );
}

function Audiencias({ dados }: { dados: PainelJuridico }) {
  const hoje = dados.audienciasHoje;
  const prox = dados.proximaAudiencia;
  const mostrarProxima = prox !== undefined && !hoje.some((a) => a.id === prox.id);
  return (
    <Grupo titulo="Audiências de hoje" contagem={hoje.length}>
      {hoje.length === 0 && (
        <p className={VAZIO}>
          {mostrarProxima ? "Nenhuma audiência hoje." : "Nenhuma audiência marcada."}
        </p>
      )}
      <ul>
        {hoje.map((a) => (
          <LinhaDaAudiencia key={a.id} id={a.id} quando={hora(a.inicio)} titulo={a.titulo} />
        ))}
        {mostrarProxima && (
          <LinhaDaAudiencia
            id={prox.id}
            quando={`${diaCurto(diaEmSaoPaulo(prox.inicio))} ${hora(prox.inicio)}`}
            titulo={prox.titulo}
            rotulo={`Próxima, ${diasQueFaltam(prox.diasQueFaltam)}`}
          />
        )}
      </ul>
    </Grupo>
  );
}

function NovaTarefa() {
  const slots = useSlots();
  const [aberta, setAberta] = useState(false);
  if (slots.novaTarefa === undefined) return null;
  return (
    <>
      <Button variante="contorno" className="h-8 px-3 text-xs" onClick={() => setAberta(true)}>
        <Icone nome="mais" className="size-3.5" />
        Nova tarefa
      </Button>
      {aberta && slots.novaTarefa({ aoFechar: () => setAberta(false) })}
    </>
  );
}

export function PendenciasEPrazos(p: {
  dados: PainelJuridico;
  admin: boolean;
  hoje: string;
  aoVerTodas: () => void;
}) {
  const fatais = p.dados.tarefas.filter((t) => t.prazoFatal && t.status !== "concluida").length;
  const abertas = pendentes(p.dados.tarefas).length;
  const resumo = [
    plural(fatais, "prazo fatal", "prazos fatais"),
    plural(p.dados.audienciasHoje.length, "audiência hoje", "audiências hoje"),
    plural(p.dados.contadores.pendentes, "tarefa pendente", "tarefas pendentes"),
  ].join(" · ");
  return (
    <Quadro
      titulo="Pendências e prazos"
      detalhe={resumo}
      acao={<NovaTarefa />}
      rodape={
        <Button variante="fantasma" className="h-8 px-2 text-sm" onClick={p.aoVerTodas}>
          Ver todas as tarefas ({p.dados.tarefas.length})
          <Icone nome="seta" className="size-3.5" />
        </Button>
      }
    >
      <div className="space-y-5">
        <PrazosFatais tarefas={p.dados.tarefas} admin={p.admin} hoje={p.hoje} />
        <Audiencias dados={p.dados} />
        <TarefasPendentes tarefas={p.dados.tarefas} admin={p.admin} total={abertas} />
      </div>
    </Quadro>
  );
}
