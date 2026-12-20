import { Button } from "@/ui/button";
import { Label } from "@/ui/label";

import type { ErroDaPlanilha } from "../../api/erro-da-planilha";
import type { CatalogoDeCalculos, TipoDeCalculo } from "../../api/planilha";
import { dataBr, mesNumerico, textoDaFalta } from "../../formatacao";
import { CampoDoFormulario } from "./campo-do-formulario";
import { SeletorDeProcesso } from "./seletor-de-processo";
import { LIMITE_DAS_OBSERVACOES, type Planilha } from "./use-planilha";
import { camposDo, visivel } from "./valores";

type Props = { p: Planilha; catalogo: CatalogoDeCalculos; tipo: TipoDeCalculo };

// o formulário sai do catálogo (spec 094, item 1): grupos na ordem, observações sempre por último
export function FormularioDoCalculo({ p, catalogo, tipo }: Props) {
  return (
    <div className="space-y-5">
      <EscolhaDoTipo p={p} catalogo={catalogo} tipo={tipo} />
      {tipo.grupos
        .filter((g) => g.chave !== "observacoes")
        .map((g) => (
          <fieldset key={g.chave} className="space-y-3">
            <legend className="mb-2 text-sm font-semibold">{g.titulo}</legend>
            <div className="grid gap-3 sm:grid-cols-2">
              {g.campos
                .filter((c) => visivel(c, p.valores))
                .map((c) => (
                  <CampoDoFormulario
                    key={c.chave}
                    campo={c}
                    valor={p.valores[c.chave] ?? ""}
                    erros={p.erros}
                    aoMudar={(v) => p.mudar(c.chave, v)}
                  />
                ))}
            </div>
          </fieldset>
        ))}
      <SeletorDeProcesso vinculo={p.vinculo} aoEscolher={p.setVinculo} />
      <Observacoes p={p} />
      <Envio p={p} />
    </div>
  );
}

function EscolhaDoTipo({ p, catalogo, tipo }: Props) {
  return (
    <div className="space-y-2">
      <Label htmlFor="calculo-tipo" className="text-xs">
        Tipo de cálculo
      </Label>
      <select
        id="calculo-tipo"
        value={tipo.tipo}
        onChange={(e) => p.trocarTipo(e.target.value)}
        className="h-9 w-full rounded-lg border border-input bg-card px-3 text-sm"
      >
        {catalogo.itens.map((t) => (
          <option key={t.tipo} value={t.tipo}>
            {t.nome}
            {t.situacao === "em_conferencia" ? " (em conferência)" : ""}
          </option>
        ))}
      </select>
      <p className="text-[11px] text-muted-foreground tabular-nums">
        Regras de {dataBr(tipo.versaoRegras)}
        {tipo.situacao === "em_conferencia" && (
          <span className="text-atencao">
            {" "}
            · em conferência: ainda sem gabarito oficial; confira o valor antes de juntar
          </span>
        )}
      </p>
      {catalogo.indicesDesatualizados && (
        <p role="status" className="rounded-md bg-atencao-fundo px-3 py-2 text-xs text-atencao">
          Os índices do Banco Central estão desatualizados
          {catalogo.ultimoMesDeIndices != null &&
            ` (o último mês importado é ${mesNumerico(catalogo.ultimoMesDeIndices)})`}
          . A conta não passa desse mês.
        </p>
      )}
    </div>
  );
}

function Observacoes({ p }: { p: Planilha }) {
  return (
    <div className="space-y-1.5">
      <Label htmlFor="calculo-observacoes" className="text-xs">
        Observações
      </Label>
      <textarea
        id="calculo-observacoes"
        value={p.observacoes}
        onChange={(e) => p.setObservacoes(e.target.value)}
        maxLength={LIMITE_DAS_OBSERVACOES}
        rows={3}
        placeholder="Ex.: o título fixou INPC e juros de 1% ao mês"
        className="w-full rounded-lg border border-input bg-card px-3 py-2 text-sm placeholder:text-muted-foreground focus-visible:border-ring focus-visible:outline-none"
      />
      <p className="text-right text-[11px] text-muted-foreground tabular-nums">
        {p.observacoes.length} de {LIMITE_DAS_OBSERVACOES}
      </p>
    </div>
  );
}

function Envio({ p }: { p: Planilha }) {
  const erro = p.calculo.error;
  const noCampo =
    erro?.campo !== undefined && p.tipo !== undefined && campoNaTela(p.tipo, p, erro.campo);
  const temErroLocal = Object.keys(p.erros).length > 0 && erro === null;
  return (
    <div className="space-y-2">
      {erro !== null && !noCampo && (
        <div role="alert" className="space-y-1 text-xs text-destructive">
          {erro.faltando.length === 0 ? <p>{erro.message}</p> : <Faltas erro={erro} />}
        </div>
      )}
      {temErroLocal && (
        <p role="alert" className="text-xs text-destructive">
          Confira os campos marcados acima.
        </p>
      )}
      {!p.calculavel && (
        <p className="text-xs text-muted-foreground">
          Este tipo ainda não calcula pela tela; por enquanto só o previdenciário.
        </p>
      )}
      {p.refazId !== null && (
        <p className="text-xs text-muted-foreground">
          Refazendo um cálculo gravado, com as regras de hoje.
        </p>
      )}
      <Button
        onClick={p.calcular}
        disabled={p.calculo.isPending || !p.calculavel}
        className="w-full"
      >
        {p.calculo.isPending ? "Calculando..." : "Fazer o cálculo"}
      </Button>
    </div>
  );
}

function Faltas({ erro }: { erro: ErroDaPlanilha }) {
  return erro.faltando.map((f) => <p key={f.serie}>{textoDaFalta(f)}</p>);
}

// o erro só fica embaixo do campo se o campo está na tela; senão, vai para perto do botão
function campoNaTela(tipo: TipoDeCalculo, p: Planilha, campo: string): boolean {
  const chave = campo.split(/[[.]/)[0];
  return camposDo(tipo).some((c) => c.chave === chave && visivel(c, p.valores));
}
