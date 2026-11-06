import { cn } from "cn";
import { useState, type FormEvent, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useConfirmarProtocolo, type ProtocoloLido } from "../api/protocolo";
import { DIGITOS_DO_CNJ, hojeEmSaoPaulo, mascararCnj, soDigitos } from "../formatacao";
import { BuscaDeContato } from "./busca-de-contato";
import { CamposDoProcesso, useCamposDoProcesso } from "./campos-do-processo";
import { AREA_DE_TEXTO } from "./estilo";
import { AcoesDoFormulario, ErroDoFormulario } from "./formulario";

const CONFIANCA: Record<string, { rotulo: string; classe: string }> = {
  alta: { rotulo: "Leitura confiável", classe: "bg-emerald-500/10 text-emerald-700" },
  media: { rotulo: "Confira com atenção", classe: "bg-amber-500/10 text-amber-700" },
  baixa: {
    rotulo: "Documento pouco legível — revise tudo",
    classe: "bg-destructive/10 text-destructive",
  },
};

interface Props {
  lido: ProtocoloLido;
  aoGravar: (id: string, jaExistia: boolean) => void;
  aoOutro: () => void;
  aoCancelar: () => void;
}

// o NM 2.0 guarda a movimentação como texto: tipo, resumo e providências vão juntos (spec 055-B)
function textoDaMovimentacao(m: Movimentacao) {
  const lista = m.providencias
    .split("\n")
    .map((s) => s.trim())
    .filter(Boolean);
  const prov = lista.length > 0 ? "Providências:\n" + lista.map((s) => "- " + s).join("\n") : "";
  return [m.tipo.trim() || "Protocolo", m.resumo.trim(), prov].filter(Boolean).join("\n\n");
}

type Movimentacao = { data: string; tipo: string; resumo: string; providencias: string };

function useRascunho(lido: ProtocoloLido, aoGravar: Props["aoGravar"]) {
  const [numero, setNumero] = useState(mascararCnj(lido.numeroCnj ?? ""));
  const [cliente, setCliente] = useState<{ id: string; nome: string }>();
  const [mov, setMov] = useState<Movimentacao>({
    data: lido.dataProtocolo ?? hojeEmSaoPaulo(),
    tipo: lido.tipoMovimentacao ?? "",
    resumo: lido.resumo ?? "",
    providencias: lido.providencias.join("\n"),
  });
  const campos = useCamposDoProcesso({
    area: lido.area ?? "",
    parteContraria: lido.parteContraria ?? "",
  });
  const confirmar = useConfirmarProtocolo();
  function salvar(evento: FormEvent) {
    evento.preventDefault();
    const processo = { numeroCnj: soDigitos(numero), contatoId: cliente?.id, ...campos.corpo };
    const movimentacao = { dataMovimento: mov.data, texto: textoDaMovimentacao(mov) };
    confirmar.mutate({ processo, movimentacao }, { onSuccess: (r) => aoGravar(r.id, r.jaExistia) });
  }
  const completo = soDigitos(numero).length === DIGITOS_DO_CNJ && mov.data !== "";
  return {
    numero,
    setNumero,
    cliente,
    setCliente,
    mov,
    setMov,
    campos,
    confirmar,
    salvar,
    completo,
  };
}

export function RevisarProtocolo({ lido, aoGravar, aoOutro, aoCancelar }: Props) {
  const r = useRascunho(lido, aoGravar);
  return (
    <form onSubmit={r.salvar} aria-label="Revisar protocolo" className="max-w-2xl space-y-4">
      <AvisoDaLeitura lido={lido} />
      <Campo id="protocolo-numero" rotulo="Número do processo">
        <Input
          id="protocolo-numero"
          inputMode="numeric"
          className="tabular-nums"
          value={r.numero}
          onChange={(e) => r.setNumero(mascararCnj(e.target.value))}
        />
      </Campo>
      <CampoCliente cliente={r.cliente} aoMudar={r.setCliente} />
      <CamposDoProcesso campos={r.campos} />
      <CamposDaMovimentacao mov={r.mov} aoMudar={(m) => r.setMov({ ...r.mov, ...m })} />
      <ErroDoFormulario
        erro={r.confirmar.error}
        padrao="Não foi possível gravar. Tente de novo: se o processo já foi cadastrado, só a movimentação é refeita."
      />
      <div className="flex flex-wrap justify-between gap-2">
        <Button variante="fantasma" onClick={aoOutro}>
          Outro arquivo
        </Button>
        <AcoesDoFormulario
          rotulo="Confirmar e gravar"
          rotuloSalvando="Gravando…"
          salvando={r.confirmar.isPending}
          desabilitado={!r.completo}
          aoCancelar={aoCancelar}
        />
      </div>
    </form>
  );
}

function AvisoDaLeitura({ lido }: { lido: ProtocoloLido }) {
  const c = CONFIANCA[lido.confianca] ?? CONFIANCA.baixa!;
  return (
    <div className="space-y-2">
      <div className="flex items-start justify-between gap-3 rounded-md border px-3 py-2 text-xs">
        <div className="text-muted-foreground">
          <p className="font-medium text-foreground">Lido pela IA — confira antes de gravar</p>
          <p>Campos em branco são os que a IA não encontrou no documento.</p>
          {lido.observacoes !== null && <p className="mt-1">{lido.observacoes}</p>}
        </div>
        <span className={cn("shrink-0 rounded px-1.5 py-0.5 font-medium", c.classe)}>
          {c.rotulo}
        </span>
      </div>
      <p className="text-xs text-muted-foreground">
        Se o número já estiver cadastrado, só a movimentação é registrada — nada é duplicado.
      </p>
    </div>
  );
}

function CampoCliente(p: {
  cliente?: { id: string; nome: string };
  aoMudar: (c?: { id: string; nome: string }) => void;
}) {
  if (p.cliente === undefined) {
    return (
      <Campo id="protocolo-cliente" rotulo="Cliente (opcional)">
        <BuscaDeContato id="protocolo-cliente" aoEscolher={p.aoMudar} />
      </Campo>
    );
  }
  return (
    <div className="flex max-w-sm items-center justify-between gap-2 text-sm">
      <span>
        Cliente: <strong>{p.cliente.nome}</strong>
      </span>
      <Button variante="contorno" className="h-8" onClick={() => p.aoMudar(undefined)}>
        Trocar cliente
      </Button>
    </div>
  );
}

function CamposDaMovimentacao(p: {
  mov: Movimentacao;
  aoMudar: (m: Partial<Movimentacao>) => void;
}) {
  return (
    <>
      <div className="grid gap-4 sm:grid-cols-2">
        <Campo id="protocolo-data" rotulo="Data do protocolo">
          <Input
            id="protocolo-data"
            type="date"
            max={hojeEmSaoPaulo()}
            value={p.mov.data}
            onChange={(e) => p.aoMudar({ data: e.target.value })}
          />
        </Campo>
        <Campo id="protocolo-tipo" rotulo="Tipo de movimentação">
          <Input
            id="protocolo-tipo"
            placeholder="Ex: Petição inicial"
            value={p.mov.tipo}
            onChange={(e) => p.aoMudar({ tipo: e.target.value })}
          />
        </Campo>
      </div>
      <Texto
        id="protocolo-resumo"
        rotulo="Resumo"
        valor={p.mov.resumo}
        aoMudar={(resumo) => p.aoMudar({ resumo })}
      />
      <Texto
        id="protocolo-providencias"
        rotulo="Providências (uma por linha)"
        valor={p.mov.providencias}
        aoMudar={(providencias) => p.aoMudar({ providencias })}
      />
    </>
  );
}

function Campo(p: { id: string; rotulo: string; children: ReactNode }) {
  return (
    <div className="space-y-1">
      <Label htmlFor={p.id}>{p.rotulo}</Label>
      {p.children}
    </div>
  );
}

function Texto(p: { id: string; rotulo: string; valor: string; aoMudar: (v: string) => void }) {
  return (
    <Campo id={p.id} rotulo={p.rotulo}>
      <textarea
        id={p.id}
        rows={3}
        className={AREA_DE_TEXTO}
        value={p.valor}
        onChange={(e) => p.aoMudar(e.target.value)}
      />
    </Campo>
  );
}
