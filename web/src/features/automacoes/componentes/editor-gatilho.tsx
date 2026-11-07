import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { gatilhosDo, type Catalogo } from "../api/catalogo";
import { useFontes } from "../api/opcoes";
import type { Rascunho } from "../regra";
import { DIRECOES, opcoesDe } from "../rotulos";
import { Escolha, ErroDoCampo } from "./campo";

interface Props {
  catalogo: Catalogo;
  rascunho: Rascunho;
  erro?: string;
  aoMudar: (m: Partial<Rascunho>) => void;
}

export function EditorDoGatilho({ catalogo, rascunho: r, erro, aoMudar }: Props) {
  const config = r.configGatilho ?? {};
  return (
    <fieldset className="space-y-2">
      <legend className="text-sm font-medium">Quando</legend>
      <Escolha
        id="regra-gatilho"
        rotulo="Gatilho"
        valor={r.gatilho}
        opcoes={gatilhosDo(catalogo, r.alvo).map((g) => [g.chave, g.rotulo] as const)}
        aoMudar={(gatilho) => aoMudar({ gatilho })}
      />
      {r.gatilho === "lead.recebido" && (
        <Fonte
          valor={config.fonteId}
          aoMudar={(fonteId) => aoMudar({ configGatilho: { fonteId } })}
        />
      )}
      {r.gatilho === "sem_resposta" && <SemResposta rascunho={r} erro={erro} aoMudar={aoMudar} />}
      <ErroDoCampo id="regra-prazo-erro">{erro}</ErroDoCampo>
    </fieldset>
  );
}

function SemResposta({ rascunho: r, erro, aoMudar }: Omit<Props, "catalogo">) {
  const config = r.configGatilho ?? {};
  return (
    <div className="flex flex-wrap items-center gap-2 text-sm">
      <span>há</span>
      <Input
        type="number"
        min={1}
        aria-label="Quantidade"
        aria-invalid={erro !== undefined}
        className="w-20 tabular-nums"
        value={Number.isNaN(r.quantidade) ? "" : r.quantidade}
        onChange={(e) => aoMudar({ quantidade: e.target.valueAsNumber })}
      />
      <div className="w-28">
        <Escolha
          id="regra-unidade"
          rotulo="Unidade"
          valor={r.unidade}
          opcoes={
            [
              ["horas", "horas"],
              ["dias", "dias"],
            ] as const
          }
          aoMudar={(unidade) => aoMudar({ unidade })}
        />
      </div>
      <div className="w-44">
        <Escolha
          id="regra-direcao"
          rotulo="Sem resposta de quem"
          valor={config.direcao ?? "do_cliente"}
          opcoes={opcoesDe(DIRECOES)}
          aoMudar={(direcao) => aoMudar({ configGatilho: { ...config, direcao } })}
        />
      </div>
    </div>
  );
}

function Fonte({ valor, aoMudar }: { valor?: string; aoMudar: (id?: string) => void }) {
  const fontes = useFontes();
  const lista = fontes.data ?? [];
  return (
    <div className="space-y-1.5">
      <Label htmlFor="regra-fonte">Só da fonte (opcional)</Label>
      <Escolha
        id="regra-fonte"
        valor={valor ?? "todas"}
        opcoes={[["todas", "Qualquer fonte"], ...lista.map((f) => [f.id, f.nome] as const)]}
        aoMudar={(id) => aoMudar(id === "todas" ? undefined : id)}
      />
      {fontes.isError && (
        <p className="text-sm text-muted-foreground">Não foi possível ler as fontes de lead.</p>
      )}
    </div>
  );
}
