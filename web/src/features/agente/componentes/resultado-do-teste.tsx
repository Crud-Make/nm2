import type { TesteAgente } from "../api/teste";
import { fraseDoVeto } from "../textos-dos-atendimentos";

const confianca = new Intl.NumberFormat("pt-BR", {
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
});

// para qual agente a mensagem iria pelo roteador (spec 029, cenário 2); ausente sem agentes criados ligados
function Escolha({ escolha }: { escolha: NonNullable<TesteAgente["escolha"]> }) {
  const destino =
    escolha.agenteId === undefined ? "Atendimento automático" : (escolha.nome ?? "Agente sem nome");
  return (
    <p className="text-sm">
      <span className="font-medium">Iria para:</span> {destino}{" "}
      <span className="text-muted-foreground tabular-nums">
        (confiança {confianca.format(escolha.confianca)})
      </span>
    </p>
  );
}

export function ResultadoDoTeste({ teste }: { teste: TesteAgente }) {
  const nada = teste.respostas.length === 0 && teste.passaria === undefined;
  return (
    <div aria-label="Resultado do teste" className="space-y-4">
      {teste.escolha !== undefined && <Escolha escolha={teste.escolha} />}
      {teste.respostas.length > 0 && (
        <div className="space-y-2">
          <h3 className="text-sm font-medium">Sairia ao cliente</h3>
          <ol className="space-y-2">
            {teste.respostas.map((resposta, i) => (
              <li
                // a ordem é a do envio e a lista não muda depois de pronta
                key={i}
                className="max-w-prose rounded-lg border border-border bg-card px-3 py-2 text-sm whitespace-pre-wrap"
              >
                {resposta}
              </li>
            ))}
          </ol>
        </div>
      )}
      {teste.passaria !== undefined && (
        <p className="text-sm">
          <span className="font-medium">Passaria ao advogado:</span> {teste.passaria}
        </p>
      )}
      {nada && <p className="text-sm text-muted-foreground">Nenhuma mensagem sairia ao cliente.</p>}
      {teste.vetos.length > 0 && <Vetos codigos={teste.vetos} />}
    </div>
  );
}

function Vetos({ codigos }: { codigos: string[] }) {
  return (
    <div className="space-y-1">
      <h3 className="text-sm font-medium">Barrado antes de sair</h3>
      <ol className="list-decimal space-y-1 pl-5 text-sm text-texto-2">
        {codigos.map((codigo, i) => (
          // o mesmo veto pode barrar mais de uma tentativa; a posição é a identidade
          <li key={`${i}-${codigo}`}>{fraseDoVeto(codigo)}</li>
        ))}
      </ol>
    </div>
  );
}
