import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";
import { Input } from "@/ui/input";

import {
  useAcoesDoCaco,
  useConfigDoCaco,
  useDesfazerAcao,
  useRetomarCaco,
  useSalvarConfig,
  useSuspenderCaco,
  type CacoAcao,
  type CacoConfig,
} from "../../api/caco";
import { useSouAdmin } from "../../api/conectores";
import { horaDaMensagem } from "../../formatacao";
import { OQueLembra } from "./memorias-do-caco";
import { OQuePesquisou } from "./pesquisas-do-caco";

export function DesfazerAcao({ acao }: { acao: CacoAcao }) {
  const desfazer = useDesfazerAcao();
  if (acao.desfeitaEm !== undefined)
    return <p className="text-xs text-muted-foreground">Desfeita</p>;
  if (!acao.podeDesfazer) return null;
  return (
    <div>
      <Button
        variante="contorno"
        className="h-7 text-xs"
        disabled={desfazer.isPending}
        onClick={() => desfazer.mutate(acao.id)}
      >
        {desfazer.isPending ? "Desfazendo..." : "Desfazer"}
      </Button>
      {desfazer.isError && (
        <p role="alert" className="mt-1 text-xs text-destructive">
          {ehStatus(desfazer.error, 409)
            ? "Esta ação não pode mais ser desfeita."
            : "Não foi possível desfazer. Tente de novo."}
        </p>
      )}
    </div>
  );
}

function OQueFez() {
  const q = useAcoesDoCaco();
  if (q.isPending)
    return (
      <Carregando rotulo="Carregando ações">
        <Esqueleto className="h-24 w-full" />
      </Carregando>
    );
  if (q.isError)
    return <EstadoErro mensagem="Não foi possível ler as ações." aoTentar={() => void q.refetch()} />;
  if (q.data.length === 0) return <EstadoVazio titulo="O Caco ainda não agiu sozinho." />;
  return (
    <ul className="divide-y">
      {q.data.map((a) => (
        <li key={a.id} className="flex items-start gap-2 py-2 text-sm">
          <div className="min-w-0 flex-1">
            <p className="break-words">{a.resumo}</p>
            <p className="text-xs text-muted-foreground tabular-nums">{horaDaMensagem(a.criadaEm)}</p>
          </div>
          <DesfazerAcao acao={a} />
        </li>
      ))}
    </ul>
  );
}

const HORAS = Array.from({ length: 24 }, (_, h) => h);

function FormDaRodada({ inicial }: { inicial: CacoConfig }) {
  const salvar = useSalvarConfig();
  const [c, setC] = useState(inicial);
  const hora = (campo: "horaInicio" | "horaFim", rotulo: string) => (
    <label className="flex items-center gap-2">
      {rotulo}
      <select
        className="rounded border bg-background px-2 py-1"
        value={c[campo]}
        onChange={(e) => setC({ ...c, [campo]: Number(e.target.value) })}
      >
        {HORAS.map((h) => (
          <option key={h} value={h}>
            {h}h
          </option>
        ))}
      </select>
    </label>
  );
  return (
    <form
      className="space-y-2 text-sm"
      onSubmit={(e) => {
        e.preventDefault();
        salvar.mutate({ ligado: c.ligado, horaInicio: c.horaInicio, horaFim: c.horaFim });
      }}
    >
      <label className="flex items-center gap-2">
        <input type="checkbox" checked={c.ligado} onChange={(e) => setC({ ...c, ligado: e.target.checked })} />
        Caco age sozinho a cada 30 min
      </label>
      <div className="flex gap-4">
        {hora("horaInicio", "Das")}
        {hora("horaFim", "às")}
      </div>
      {salvar.isError && (
        <p role="alert" className="text-xs text-destructive">
          Não foi possível salvar. Tente de novo.
        </p>
      )}
      {salvar.isSuccess && <p role="status" className="text-xs text-muted-foreground">Salvo.</p>}
      <Button type="submit" className="h-8 text-xs" disabled={salvar.isPending}>
        Salvar
      </Button>
    </form>
  );
}

function Rodada() {
  const q = useConfigDoCaco();
  if (q.isPending)
    return (
      <Carregando rotulo="Carregando a rodada">
        <Esqueleto className="h-16 w-full" />
      </Carregando>
    );
  if (q.isError)
    return <EstadoErro mensagem="Não foi possível ler a rodada." aoTentar={() => void q.refetch()} />;
  return <FormDaRodada inicial={q.data} />;
}

// spec 092: suspender corta consultas e cartões na hora; retomar exige motivo
function Emergencia() {
  const q = useConfigDoCaco();
  const suspender = useSuspenderCaco();
  const retomar = useRetomarCaco();
  const [motivo, setMotivo] = useState("");
  if (q.isPending)
    return (
      <Carregando rotulo="Carregando o estado do Caco">
        <Esqueleto className="h-10 w-full" />
      </Carregando>
    );
  if (q.isError)
    return <EstadoErro mensagem="Não foi possível ler o estado do Caco." aoTentar={() => void q.refetch()} />;
  if (q.data.suspenso !== true)
    return (
      <div className="space-y-2 text-sm">
        <p>Ativo. Teto de autonomia: nível {q.data.tetoNivel ?? "—"}.</p>
        {suspender.isError && (
          <p role="alert" className="text-xs text-destructive">
            Não foi possível suspender. Tente de novo.
          </p>
        )}
        <Button
          variante="contorno"
          className="h-8 text-xs text-destructive"
          disabled={suspender.isPending}
          onClick={() => {
            if (window.confirm("Suspender o Caco? Consultas e cartões pendentes param até alguém retomar."))
              suspender.mutate();
          }}
        >
          Suspender Caco
        </Button>
      </div>
    );
  return (
    <form
      className="space-y-2 text-sm"
      onSubmit={(e) => {
        e.preventDefault();
        retomar.mutate(motivo.trim(), { onSuccess: () => setMotivo("") });
      }}
    >
      <p className="font-medium text-destructive">
        Suspenso{q.data.suspensoEm ? ` desde ${horaDaMensagem(q.data.suspensoEm)}` : ""}.
      </p>
      <label className="block space-y-1">
        <span>Motivo para retomar</span>
        <Input value={motivo} maxLength={500} required onChange={(e) => setMotivo(e.target.value)} />
      </label>
      {retomar.isError && (
        <p role="alert" className="text-xs text-destructive">
          Não foi possível retomar. Tente de novo.
        </p>
      )}
      <Button type="submit" className="h-8 text-xs" disabled={retomar.isPending || motivo.trim() === ""}>
        Retomar
      </Button>
    </form>
  );
}

// spec 078: o que o Caco lembra, o que fez sozinho e (admin) a rodada; specs 115 e 116: (admin) o que pesquisou
export function PainelDoCaco() {
  const admin = useSouAdmin();
  return (
    <div className="mx-auto w-full max-w-2xl space-y-6 overflow-y-auto p-4">
      <section aria-labelledby="caco-fez">
        <h3 id="caco-fez" className="font-semibold">O que o Caco fez</h3>
        <OQueFez />
      </section>
      <section aria-labelledby="caco-lembra">
        <h3 id="caco-lembra" className="font-semibold">O que o Caco lembra</h3>
        <OQueLembra />
      </section>
      {admin.data === true && (
        <section aria-labelledby="caco-emergencia">
          <h3 id="caco-emergencia" className="font-semibold">Interrupção de emergência</h3>
          <Emergencia />
        </section>
      )}
      {admin.data === true && (
        <section aria-labelledby="caco-rodada">
          <h3 id="caco-rodada" className="font-semibold">Rodada</h3>
          <Rodada />
        </section>
      )}
      {/* por último: são até 100 linhas, e a interrupção de emergência não pode ficar embaixo delas */}
      {admin.data === true && (
        <section aria-labelledby="caco-pesquisou">
          <h3 id="caco-pesquisou" className="font-semibold">O que o Caco pesquisou na internet, em tribunais e em leis</h3>
          <OQuePesquisou />
        </section>
      )}
    </div>
  );
}

// mensagem da conversa "Caco — avisos" com ação: o botão sai da lista de ações (spec 078)
export function DesfazerDaMensagem({ id }: { id: string }) {
  const q = useAcoesDoCaco();
  const acao = q.data?.find((a) => a.id === id);
  return acao === undefined ? null : <DesfazerAcao acao={acao} />;
}
