//go:build demo

package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// term builds the screen of an agent's window: its transcript, and at the bottom what the agent
// shows while it works, waits or is idle. The screen has exactly rows lines, as screen's window
// has, so that the overview shows it full at any size.
type term struct {
	cols, rows  int
	dir, branch string
}

func (t term) rule() string { return strings.Repeat("─", t.cols) }

// status is the line under the input: the edit mode on the left, where the agent works on the
// right.
func (t term) status() string {
	left := "  ⏵⏵ accept edits on (shift+tab to cycle)"
	right := t.dir + " · " + t.branch
	pad := max(t.cols-ansi.StringWidth(left)-ansi.StringWidth(right)-2, 3)
	return left + strings.Repeat(" ", pad) + right
}

// compose puts the tail of the transcript above the bottom lines. An earlier task of the agent
// in the same directory comes first, as it would on a screen that has been running for a while.
func (t term) compose(blocks [][]string, bottom []string) []string {
	var body []string
	for _, b := range earlier[t.dir] {
		body = append(body, b...)
	}
	for _, b := range blocks {
		body = append(body, b...)
	}
	n := t.rows - len(bottom)
	if len(body) > n {
		body = body[len(body)-n:]
	}
	out := make([]string, 0, t.rows)
	for i := len(body); i < n; i++ {
		out = append(out, "")
	}
	return append(append(out, body...), bottom...)
}

// idle is the screen of an agent that waits for the next prompt.
func (t term) idle(blocks ...[]string) []string {
	return t.compose(blocks, []string{t.rule(), "❯ ", t.rule(), t.status()})
}

// busy is the screen of an agent at work.
func (t term) busy(spinner string, blocks ...[]string) []string {
	return t.compose(blocks, []string{"✻ " + spinner, "", t.rule(), "❯ ", t.rule(), t.status()})
}

// ask is the screen of an agent that shows a dialog.
func (t term) ask(dialog []string, blocks ...[]string) []string {
	return t.compose(blocks, append(append([]string{t.rule()}, dialog...), "", " Esc to cancel"))
}

// fresh is the screen of an agent that has just started: its content begins at the top and the
// input line follows it.
func (t term) fresh(spinner string, blocks ...[]string) []string {
	var out []string
	for _, b := range blocks {
		out = append(out, b...)
	}
	if spinner != "" {
		out = append(out, "✻ "+spinner, "")
	}
	out = append(out, t.rule(), "❯ ", t.rule(), t.status())
	for len(out) < t.rows {
		out = append(out, "")
	}
	return out
}

// The parts of a transcript.

func you(s string) []string { return []string{"❯ " + s, ""} }

func tool(name, arg string, result ...string) []string {
	out := []string{"⏺ " + name + "(" + arg + ")"}
	for i, r := range result {
		if i == 0 {
			out = append(out, "  ⎿  "+r)
		} else {
			out = append(out, "     "+r)
		}
	}
	return append(out, "")
}

func edit(file, summary string, diff ...string) []string {
	return tool("Update", file, append([]string{summary}, diff...)...)
}

// d is a line of a diff: its number, + or - or a space, and the code.
func d(n int, sign, code string) string { return fmt.Sprintf("     %4d %s %s", n, sign, code) }

func say(lines ...string) []string {
	out := []string{"⏺ " + lines[0]}
	for _, l := range lines[1:] {
		out = append(out, "  "+l)
	}
	return append(out, "")
}

func todos(items ...string) []string {
	out := []string{"⏺ Update Todos"}
	for i, it := range items {
		if i == 0 {
			out = append(out, "  ⎿  "+it)
		} else {
			out = append(out, "     "+it)
		}
	}
	return append(out, "")
}

// The colors of a shell prompt and of git, for the plain screen session of the demo.
func prompt(dir, cmd string) string {
	return "\x1b[38;5;114mdev@laptop\x1b[0m \x1b[38;5;75m" + dir + "\x1b[0m \x1b[38;5;246m$\x1b[0m " + cmd
}

func commit(hash, refs, msg string) string {
	if refs != "" {
		refs = "\x1b[38;5;179m(\x1b[38;5;80m" + refs + "\x1b[38;5;179m)\x1b[0m "
	}
	return "\x1b[38;5;179m" + hash + "\x1b[0m " + refs + msg
}

// demoScreens returns the screens of the demo's sessions for a window of cols×rows, by session
// key.
func demoScreens(cols, rows int) map[string][]string {
	at := func(dir, branch string) term { return term{cols: cols, rows: rows, dir: dir, branch: branch} }
	s := map[string][]string{}

	billing := at("~/src/billing-api", "feature/rounding")
	s["41207.billing-api"] = billing.ask([]string{
		" Bash command",
		"",
		"   ./mvnw -q verify -pl billing-core",
		"   Build and test the billing module, including the integration tests",
		"",
		" Do you want to proceed?",
		" ❯ 1. Yes",
		"   2. Yes, and don't ask again for ./mvnw commands in ~/src/billing-api",
		"   3. No",
	}, billingWork()...)

	s["52310.payment-gateway"] = at("~/src/payment-gateway", "feature/idempotency").busy(
		"Running the tests… (41s · ↓ 3.2k tokens · esc to interrupt)",
		append(paymentWork(), tool("Bash", "go test -race ./internal/payments/...", "Running…"))...)

	k8s := at("~/src/k8s-operator", "feature/backup-retry")
	s["52977.k8s-operator"] = k8s.busy("Watching the Backup… (2m 14s · ↓ 4.0k tokens · esc to interrupt)",
		you("The Backup controller should retry failed snapshots with exponential backoff, at most five times."),
		tool("Read", "internal/controller/backup_controller.go", "Read 243 lines"),
		tool("Read", "api/v1/backup_types.go", "Read 97 lines"),
		edit("api/v1/backup_types.go", "Updated api/v1/backup_types.go with 4 additions",
			d(41, " ", "type BackupStatus struct {"),
			d(42, "+", "	// Attempts counts the failed snapshots since the last success."),
			d(43, "+", "	Attempts int32 `json:\"attempts,omitempty\"`"),
			d(44, "+", "	// NextAttempt is when the controller tries again."),
			d(45, "+", "	NextAttempt *metav1.Time `json:\"nextAttempt,omitempty\"`")),
		edit("internal/controller/backup_controller.go", "Updated internal/controller/backup_controller.go with 6 additions and 1 removal",
			d(118, " ", "if err := r.snapshot(ctx, &backup); err != nil {"),
			d(119, "-", "	return ctrl.Result{}, err"),
			d(119, "+", "	backup.Status.Attempts++"),
			d(120, "+", "	if backup.Status.Attempts > maxAttempts {"),
			d(121, "+", "		return r.fail(ctx, &backup, \"SnapshotFailed\", err)"),
			d(122, "+", "	}"),
			d(123, "+", "	return ctrl.Result{RequeueAfter: backoff(backup.Status.Attempts)}, r.Status().Update(ctx, &backup)"),
			d(124, " ", "}")),
		tool("Bash", "make manifests generate",
			"controller-gen rbac:roleName=manager-role crd webhook paths=\"./...\" output:crd:artifacts:config=config/crd/bases",
			"controller-gen object:headerFile=\"hack/boilerplate.go.txt\" paths=\"./...\""),
		tool("Bash", "go test ./internal/controller/... -run Backup",
			"ok  	github.com/acme/k8s-operator/internal/controller	12.877s"),
		say("The backoff is 30s, 1m, 2m, 4m and 8m; after the fifth failure the Backup gets the condition",
			"SnapshotFailed and an event. Now an end-to-end check against the kind cluster."),
		tool("Bash", "kubectl apply -k config/samples && kubectl get backups -w",
			"NAME             PHASE      ATTEMPTS   NEXT ATTEMPT",
			"nightly-orders   Pending    0",
			"nightly-orders   Retrying   1          30s",
			"nightly-orders   Retrying   2          1m",
			"nightly-orders   Retrying   3          2m"),
	)

	s["53001.grpc-gateway"] = at("~/src/grpc-gateway", "main").idle(grpcWork()...)

	batch := at("~/src/spring-batch", "perf/chunk-size")
	s["49876.spring-batch"] = batch.idle(
		you("The nightly settlement job takes 47 minutes. Find out why and make it faster."),
		tool("Read", "src/main/java/batch/SettlementJobConfig.java", "Read 164 lines"),
		tool("Bash", "./gradlew bootRun --args='--job=settlement --dry-run' | tail -3",
			"Step settle: read 1,204,331 items in 2,811 s",
			"Step settle: commit interval 10, 120,434 transactions",
			"Job settlement: COMPLETED in 47m 02s"),
		say("The step commits every 10 items, so it opens 120,000 transactions, and the reader loads each",
			"merchant with its own query. A chunk size of 1000 and a paged reader with a join should help."),
		edit("src/main/java/batch/SettlementJobConfig.java", "Updated src/main/java/batch/SettlementJobConfig.java with 4 additions and 3 removals",
			d(71, "-", "return steps.get(\"settle\").<Payment, Settlement>chunk(10, tx)"),
			d(72, "-", "        .reader(paymentReader)"),
			d(71, "+", "return steps.get(\"settle\").<Payment, Settlement>chunk(1000, tx)"),
			d(72, "+", "        .reader(pagedReader(\"select p, m from Payment p join fetch p.merchant m\", 1000))"),
			d(73, " ", "        .processor(settlementProcessor)"),
			d(74, " ", "        .writer(settlementWriter)")),
		tool("Bash", "./gradlew test", "BUILD SUCCESSFUL in 1m 12s", "38 actionable tasks: 6 executed, 32 up-to-date"),
		tool("Bash", "./gradlew bootRun --args='--job=settlement --dry-run' | tail -3",
			"Step settle: read 1,204,331 items in 401 s",
			"Step settle: commit interval 1000, 1,205 transactions",
			"Job settlement: COMPLETED in 6m 58s"),
		say("The job takes 7 minutes instead of 47 now. Most of the gain comes from the larger chunks; the",
			"join removes 1.2 million queries for the merchants. The results are identical: I compared the",
			"settlement totals of both runs per merchant, and all 8,312 match."),
	)

	s["53311.web-frontend"] = at("~/src/web-frontend", "feature/checkout-retry").busy(
		"Checking the types… (1m 03s · ↓ 2.7k tokens · esc to interrupt)", webWork()...)

	s["40011.notes"] = shellScreen(cols, rows)

	inv := at("~/src/inventory-svc", "feature/reorder")
	s["agents:8812.inventory-svc"] = inv.ask([]string{
		" Create file",
		" src/main/java/shop/stock/ReorderPolicy.java",
		"",
		"    1 package shop.stock;",
		"    2 ",
		"    3 import java.util.Objects;",
		"    4 ",
		"    5 /** When to reorder a product, and how many units at a time. */",
		"    6 public record ReorderPolicy(String sku, int minimum, int batch) {",
		"    7 ",
		"    8     public ReorderPolicy {",
		"    9         Objects.requireNonNull(sku);",
		"   10         if (minimum < 0 || batch <= 0) throw new IllegalArgumentException(\"minimum >= 0, batch > 0\");",
		"   11     }",
		"   12 ",
		"   13     public boolean due(int onHand) { return onHand < minimum; }",
		"   14 }",
		"",
		" Do you want to create ReorderPolicy.java?",
		" ❯ 1. Yes",
		"   2. No",
	}, inventoryWork()...)

	erp := at("~/work/legacy-erp", "migrate/invoices")
	s["agents:9120.legacy-erp"] = erp.busy("Reading the posting program… (3m 40s · ↓ 6.1k tokens · esc to interrupt)",
		you("Port the invoice copybook INVOICE.cpy to a Java record and keep the field layout in a test."),
		tool("Read", "cobol/copybooks/INVOICE.cpy", "Read 46 lines"),
		tool("Bash", "sed -n 1,9p cobol/copybooks/INVOICE.cpy",
			"01  INVOICE-RECORD.",
			"    05  INV-NUMBER        PIC 9(10).",
			"    05  INV-DATE          PIC 9(8).",
			"    05  INV-CUSTOMER      PIC X(12).",
			"    05  INV-AMOUNT        PIC S9(9)V99 COMP-3.",
			"    05  INV-CURRENCY      PIC X(3).",
			"    05  INV-STATUS        PIC X.",
			"        88  INV-OPEN      VALUE 'O'.",
			"        88  INV-PAID      VALUE 'P'."),
		tool("Write", "src/main/java/erp/invoice/Invoice.java", "Wrote 58 lines to src/main/java/erp/invoice/Invoice.java"),
		tool("Write", "src/test/java/erp/invoice/InvoiceLayoutTest.java", "Wrote 96 lines to src/test/java/erp/invoice/InvoiceLayoutTest.java"),
		tool("Bash", "./mvnw -q test -Dtest=InvoiceLayoutTest", "Tests run: 12, Failures: 0, Errors: 0, Skipped: 0"),
		say("All 12 fields map one to one, and the test reads a real record from the test data. INV-AMOUNT",
			"is packed decimal; INVPOST rounds it before posting, so I'm checking how before porting it."),
		tool("Read", "cobol/src/INVPOST.cbl", "Read 1204 lines"),
		tool("Grep", "pattern: \"ROUNDED\", path: \"cobol/src\"", "Found 9 lines in 3 files"),
	)

	s["agents:9177.db-migrations"] = at("~/work/db-migrations", "main").idle(
		you("Add the table for reorder policies: inventory-svc needs sku, minimum and batch."),
		tool("Read", "sql/V41__supplier_lead_time.sql", "Read 14 lines"),
		tool("Write", "sql/V42__reorder_policy.sql", "Wrote 11 lines to sql/V42__reorder_policy.sql"),
		tool("Bash", "cat sql/V42__reorder_policy.sql",
			"create table stock.reorder_policy (",
			"    sku      varchar(32) primary key references stock.product (sku),",
			"    minimum  integer not null check (minimum >= 0),",
			"    batch    integer not null check (batch > 0),",
			"    updated  timestamptz not null default now()",
			");"),
		tool("Bash", "flyway -environment=dev migrate",
			"Successfully applied 1 migration to schema \"stock\", now at version v42 (execution time 00:00.084s)"),
		tool("Bash", "flyway -environment=dev validate", "Successfully validated 42 migrations (execution time 00:00.031s)"),
		tool("Bash", "flyway -environment=dev info | tail -4",
			"| Versioned | 40      | order archive          | SQL  | 2026-11-27 09:12:44 | Success |",
			"| Versioned | 41      | supplier lead time     | SQL  | 2026-12-01 16:40:02 | Success |",
			"| Versioned | 42      | reorder policy         | SQL  | 2026-12-04 13:51:19 | Success |",
			"+-----------+---------+------------------------+------+---------------------+---------+"),
		say("V42 creates stock.reorder_policy with sku as primary key and checks for minimum and batch.",
			"It is applied in dev; inventory-svc can use it now."),
	)

	s["gpu:3301.ranker-train"] = at("~/ml/ranker", "exp/listwise").busy("Training… epoch 10/20 (41m 18s · esc to interrupt)",
		you("Train the listwise ranker on the November clicks, 20 epochs, and stop early if NDCG@10 stalls."),
		tool("Read", "configs/listwise.yaml", "Read 52 lines"),
		edit("configs/listwise.yaml", "Updated configs/listwise.yaml with 2 additions and 1 removal",
			d(13, " ", "optimizer: {name: adamw, lr: 0.0003, weight_decay: 0.01}"),
			d(14, "-", "epochs: 10"),
			d(14, "+", "epochs: 20"),
			d(15, "+", "early_stopping: {metric: ndcg@10, patience: 3}")),
		tool("Bash", "nvidia-smi --query-gpu=name,memory.used,memory.total --format=csv",
			"name, memory.used [MiB], memory.total [MiB]",
			"NVIDIA A100-SXM4-80GB, 312 MiB, 81920 MiB"),
		tool("Bash", "python train.py --config configs/listwise.yaml --data clicks-2026-11",
			"loaded 41,233,108 clicks, 2,104,557 queries",
			"epoch  1/20  loss 0.6931  ndcg@10 0.512  mrr 0.441  4m 02s",
			"epoch  2/20  loss 0.5810  ndcg@10 0.548  mrr 0.468  4m 05s",
			"epoch  3/20  loss 0.5244  ndcg@10 0.571  mrr 0.482  4m 03s",
			"epoch  4/20  loss 0.4902  ndcg@10 0.584  mrr 0.490  4m 06s",
			"epoch  5/20  loss 0.4655  ndcg@10 0.593  mrr 0.497  4m 04s",
			"epoch  6/20  loss 0.4471  ndcg@10 0.599  mrr 0.501  4m 05s",
			"epoch  7/20  loss 0.4330  ndcg@10 0.604  mrr 0.503  4m 03s",
			"epoch  8/20  loss 0.4214  ndcg@10 0.608  mrr 0.506  4m 04s",
			"epoch  9/20  loss 0.4121  ndcg@10 0.611  mrr 0.507  4m 05s",
			"saved checkpoint runs/listwise/epoch-09.pt"),
	)

	eval := at("~/ml/eval", "main")
	s["gpu:3342.eval-harness"] = eval.ask([]string{
		" ☐ Release gate",
		"",
		" Which metric should decide whether the new ranker is released?",
		"",
		" ❯ 1. NDCG@10",
		"      Quality of the first page of results, weighted by position",
		"   2. MRR",
		"      How high the first relevant result appears",
		"   3. Recall@50",
		"      How many relevant results reach the reranking stage",
		"   4. Type something.",
	}, evalWork()...)
	return s
}

func billingWork() [][]string {
	return [][]string{
		you("Add the VAT of each line item to the invoice PDF, next to the net amount."),
		tool("Read", "src/main/java/billing/pdf/InvoiceTemplate.java", "Read 211 lines"),
		edit("src/main/java/billing/pdf/InvoiceTemplate.java", "Updated src/main/java/billing/pdf/InvoiceTemplate.java with 1 addition and 1 removal",
			d(88, " ", "for (LineItem item : invoice.items()) {"),
			d(89, "-", "    row(item.description(), item.net());"),
			d(89, "+", "    row(item.description(), item.net(), item.vat());"),
			d(90, " ", "}")),
		tool("Bash", "./mvnw -q test -pl billing-pdf", "Tests run: 57, Failures: 0, Errors: 0, Skipped: 0"),
		say("The PDF shows the VAT of every line item now; the snapshot tests are updated."),
		you("Round each line item before summing the invoice total, and add a test for it."),
		tool("Read", "src/main/java/billing/InvoiceCalculator.java", "Read 142 lines"),
		tool("Grep", "pattern: \"setScale\\(\", path: \"src/main/java\"", "Found 3 files"),
		edit("src/main/java/billing/InvoiceCalculator.java", "Updated src/main/java/billing/InvoiceCalculator.java with 4 additions and 2 removals",
			d(57, " ", "BigDecimal total = BigDecimal.ZERO;"),
			d(58, "-", "for (LineItem item : items) total = total.add(item.net());"),
			d(59, "-", "return total.setScale(2, RoundingMode.HALF_UP);"),
			d(58, "+", "for (LineItem item : items) {"),
			d(59, "+", "    total = total.add(item.net().setScale(2, RoundingMode.HALF_UP));"),
			d(60, "+", "}"),
			d(61, "+", "return total;")),
		edit("src/test/java/billing/InvoiceCalculatorTest.java", "Updated src/test/java/billing/InvoiceCalculatorTest.java with 7 additions",
			d(112, "+", "@Test"),
			d(113, "+", "void roundsEachLineItemBeforeSumming() {"),
			d(114, "+", "    var items = List.of(item(\"0.005\"), item(\"0.005\"), item(\"0.005\"));"),
			d(115, "+", "    assertEquals(new BigDecimal(\"0.03\"), calculator.total(items));"),
			d(116, "+", "}")),
		tool("Bash", "./mvnw -q test -pl billing-core", "Tests run: 215, Failures: 0, Errors: 0, Skipped: 2"),
		say("Line items are rounded before they are summed now, and the new test passes. Before, three items",
			"of 0.005 summed to 0.02; now each is 0.01 and the total is 0.03, as on the printed invoice."),
	}
}

func paymentWork() [][]string {
	return [][]string{
		you("Make POST /payments idempotent with an Idempotency-Key header, stored for 24 hours in Redis."),
		todos("☒ Read the payment handler and the Redis client",
			"☒ Add the idempotency middleware",
			"◼ Cover replays and key mismatches with tests",
			"☐ Update the OpenAPI spec and tell web-frontend"),
		tool("Read", "internal/payments/handler.go", "Read 188 lines"),
		tool("Read", "internal/store/redis.go", "Read 74 lines"),
		tool("Write", "internal/payments/idempotency.go", "Wrote 96 lines to internal/payments/idempotency.go"),
		edit("internal/payments/routes.go", "Updated internal/payments/routes.go with 1 addition and 1 removal",
			d(23, " ", "r := chi.NewRouter()"),
			d(24, "-", "r.Post(\"/payments\", h.Create)"),
			d(24, "+", "r.With(Idempotent(store, 24*time.Hour)).Post(\"/payments\", h.Create)")),
		edit("internal/payments/idempotency_test.go", "Updated internal/payments/idempotency_test.go with 64 additions",
			d(31, "+", "func TestReplayReturnsStoredResponse(t *testing.T) {"),
			d(32, "+", "	first := post(t, srv, \"key-1\", amount(1250))"),
			d(33, "+", "	again := post(t, srv, \"key-1\", amount(1250))"),
			d(34, "+", "	if again.Body != first.Body || again.Header.Get(\"Idempotent-Replayed\") != \"true\" {"),
			d(35, "+", "		t.Fatalf(\"replay = %v, want the stored response\", again)"),
			d(36, "+", "	}"),
			d(37, "+", "}")),
		tool("Bash", "go test -race ./internal/payments/...",
			"=== RUN   TestReplayReturnsStoredResponse",
			"--- PASS: TestReplayReturnsStoredResponse (0.02s)",
			"=== RUN   TestMismatchedAmountIsRejected",
			"--- FAIL: TestMismatchedAmountIsRejected (0.01s)",
			"    idempotency_test.go:58: status = 409, want 422",
			"FAIL	github.com/acme/payment-gateway/internal/payments	0.412s"),
		say("A replay with a different amount returns 409, but the API guidelines ask for 422 with the code",
			"idempotency_mismatch. Fixing the middleware."),
		edit("internal/payments/idempotency.go", "Updated internal/payments/idempotency.go with 2 additions and 1 removal",
			d(61, " ", "if stored.Hash != hash(body) {"),
			d(62, "-", "	http.Error(w, \"conflict\", http.StatusConflict)"),
			d(62, "+", "	writeProblem(w, http.StatusUnprocessableEntity, \"idempotency_mismatch\")"),
			d(63, "+", "	return"),
			d(64, " ", "}")),
	}
}

// paymentDone is the payment agent a little later: the tests pass and it updates the spec.
func paymentDone(cols, rows int) []string {
	t := term{cols: cols, rows: rows, dir: "~/src/payment-gateway", branch: "feature/idempotency"}
	return t.busy("Updating the OpenAPI spec… (1m 09s · ↓ 4.4k tokens · esc to interrupt)",
		append(paymentWork(),
			tool("Bash", "go test -race ./internal/payments/...",
				"--- PASS: TestReplayReturnsStoredResponse (0.02s)",
				"--- PASS: TestMismatchedAmountIsRejected (0.01s)",
				"--- PASS: TestKeyExpiresAfter24Hours (0.03s)",
				"ok  	github.com/acme/payment-gateway/internal/payments	0.388s"),
			say("All 9 tests pass. Updating the OpenAPI spec, then I'll tell web-frontend about the header."),
			edit("api/openapi.yaml", "Updated api/openapi.yaml with 9 additions",
				d(212, "+", "- name: Idempotency-Key"),
				d(213, "+", "  in: header"),
				d(214, "+", "  required: true"),
				d(215, "+", "  description: Repeats of a request with the same key return the first response."),
				d(216, "+", "  schema: {type: string, maxLength: 64}")))...)
}

func grpcWork() [][]string {
	return [][]string{
		you("Add a health check stream that reports the status of every backend."),
		tool("Read", "proto/health/v1/health.proto", "Read 38 lines"),
		edit("proto/health/v1/health.proto", "Updated proto/health/v1/health.proto with 9 additions",
			d(21, "+", "service BackendHealth {"),
			d(22, "+", "  rpc Watch(WatchRequest) returns (stream BackendStatus);"),
			d(23, "+", "}"),
			d(24, "+", ""),
			d(25, "+", "message BackendStatus {"),
			d(26, "+", "  string backend = 1;"),
			d(27, "+", "  ServingStatus status = 2;"),
			d(28, "+", "  google.protobuf.Timestamp since = 3;"),
			d(29, "+", "}")),
		tool("Bash", "buf generate && go build ./...", "(No content)"),
		tool("Write", "internal/health/watch.go", "Wrote 112 lines to internal/health/watch.go"),
		tool("Write", "internal/health/watch_test.go", "Wrote 87 lines to internal/health/watch_test.go"),
		tool("Bash", "go test -race ./internal/health/...", "ok  	github.com/acme/grpc-gateway/internal/health	1.204s"),
		tool("Bash", "grpcurl -plaintext localhost:9090 acme.health.v1.BackendHealth/Watch | head -3",
			"{ \"backend\": \"orders\", \"status\": \"SERVING\", \"since\": \"2026-12-04T13:12:09Z\" }",
			"{ \"backend\": \"payments\", \"status\": \"SERVING\", \"since\": \"2026-12-04T13:12:09Z\" }",
			"{ \"backend\": \"search\", \"status\": \"NOT_SERVING\", \"since\": \"2026-12-04T13:40:51Z\" }"),
		say("BackendHealth.Watch streams the status of every backend:",
			"• one message per backend when the stream starts, then one whenever a status changes",
			"• backends are probed every 5 seconds; three failed probes in a row mark one NOT_SERVING",
			"• the stream ends when the client cancels or the gateway shuts down",
			"The tests cover the first snapshot, a backend going down and up again, and a cancelled client."),
	}
}

func webWork() [][]string {
	return [][]string{
		you("Retry the checkout request once on a network error, without charging the customer twice."),
		tool("Read", "src/api/payments.ts", "Read 64 lines"),
		tool("Read", "src/checkout/CheckoutButton.tsx", "Read 118 lines"),
		say("A retry is only safe if the gateway recognizes it. payment-gateway is adding an",
			"Idempotency-Key header right now, so I'm asking it about the details."),
		tool("switchboard - send (MCP)", "to: \"payment-gateway\", text: \"Does a retry with the same key and a different amount return 409 or 422?\"",
			"Sent to payment-gateway"),
		tool("switchboard - wait (MCP)", "from: \"payment-gateway\"",
			"payment-gateway: 422 with the code idempotency_mismatch; it is in the OpenAPI spec now."),
		tool("Bash", "npm run generate:api", "✓ Generated src/api/generated/payments.ts from ../payment-gateway/api/openapi.yaml"),
		edit("src/api/payments.ts", "Updated src/api/payments.ts with 6 additions and 2 removals",
			d(18, "-", "export async function createPayment(body: PaymentRequest): Promise<Payment> {"),
			d(19, "-", "  return client.post(\"/payments\", body);"),
			d(18, "+", "export async function createPayment(body: PaymentRequest): Promise<Payment> {"),
			d(19, "+", "  const key = crypto.randomUUID();"),
			d(20, "+", "  const headers = { \"Idempotency-Key\": key };"),
			d(21, "+", "  return retryOnce(() => client.post(\"/payments\", body, { headers }), isNetworkError);"),
			d(22, "+", "}")),
		edit("src/api/payments.test.ts", "Updated src/api/payments.test.ts with 21 additions",
			d(40, "+", "it(\"sends the same key when it retries\", async () => {"),
			d(41, "+", "  server.failOnce(\"/payments\");"),
			d(42, "+", "  await createPayment(order);"),
			d(43, "+", "  expect(server.keys(\"/payments\")).toEqual([key, key]);"),
			d(44, "+", "});")),
		tool("Bash", "npm test -- payments",
			"✓ src/api/payments.test.ts (6 tests) 41ms",
			" Test Files  1 passed (1)",
			"      Tests  6 passed (6)"),
	}
}

func inventoryWork() [][]string {
	return [][]string{
		you("Reorder stock automatically when a product falls below its minimum; the batch size comes from the supplier."),
		tool("Read", "src/main/java/shop/stock/StockService.java", "Read 133 lines"),
		tool("Read", "src/main/java/shop/supplier/SupplierClient.java", "Read 58 lines"),
		tool("Grep", "pattern: \"reserve\\(\", path: \"src/main/java\"", "Found 4 files"),
		tool("switchboard - send (MCP)", "to: \"agents:db-migrations\", text: \"inventory-svc needs a table for reorder policies: sku, minimum, batch\"",
			"Sent to agents:db-migrations"),
		tool("switchboard - wait (MCP)", "from: \"agents:db-migrations\"",
			"db-migrations: V42 creates stock.reorder_policy (sku primary key, minimum, batch); applied in dev."),
		say("The table exists in dev. I'll add a ReorderPolicy record and check it whenever stock is reserved;",
			"the order itself goes through SupplierClient.order(sku, batch)."),
	}
}

func evalWork() [][]string {
	return [][]string{
		you("Build the evaluation that decides whether the new ranker replaces the current one."),
		tool("Read", "eval/datasets.py", "Read 120 lines"),
		tool("Read", "eval/metrics.py", "Read 88 lines"),
		tool("Write", "eval/gate.py", "Wrote 74 lines to eval/gate.py"),
		tool("Bash", "python -m eval.gate --baseline prod --candidate listwise-0.9 --dry-run",
			"judged queries: 18,400 (holdout 2026-11-24 … 2026-11-30)",
			"baseline   ndcg@10 0.598  mrr 0.512  recall@50 0.861",
			"candidate  ndcg@10 0.611  mrr 0.507  recall@50 0.874"),
		say("The candidate is better on NDCG@10 and Recall@50 but slightly worse on MRR, so the choice of",
			"the gate decides the release. Asking before I write it down."),
	}
}

// shellScreen is a plain shell in a screen session, without an agent.
func shellScreen(cols, rows int) []string {
	lines := []string{
		prompt("~/notes", "git log --oneline -8"),
		commit("a41c9e2", "HEAD -> main", "standup: idempotent payments, backup retries, ranker gate"),
		commit("7d03b18", "", "billing: rounding per line item, ask finance about old invoices"),
		commit("e52f6a0", "", "ranker: November clicks are in, train listwise next"),
		commit("1c9e477", "origin/main", "inventory: reorder policies need a table first"),
		commit("98b2d31", "", "erp: COMP-3 amounts, check how INVPOST rounds"),
		commit("4f0a6ce", "", "settlement job: 47 min, chunk size?"),
		commit("2b7e195", "", "grpc: health stream for the gateway"),
		commit("0d41a88", "", "plan for week 49"),
		prompt("~/notes", "cat today.md"),
		"\x1b[1m# Thursday\x1b[0m",
		"",
		"\x1b[38;5;114m- [x]\x1b[0m review the rounding in billing-api",
		"\x1b[38;5;114m- [x]\x1b[0m settlement job below 10 minutes (spring-batch)",
		"\x1b[38;5;246m- [ ]\x1b[0m release gate for the new ranker: NDCG@10 or MRR?",
		"\x1b[38;5;246m- [ ]\x1b[0m web-frontend retries checkout: wait for the idempotency key",
		"\x1b[38;5;246m- [ ]\x1b[0m backup retries: try against the kind cluster",
		"\x1b[38;5;246m- [ ]\x1b[0m start invoice-service like billing-api",
		"",
		"\x1b[1m## Agents\x1b[0m",
		"",
		"laptop   billing-api payment-gateway k8s-operator grpc-gateway spring-batch web-frontend",
		"agents   inventory-svc legacy-erp db-migrations",
		"gpu      ranker-train eval-harness",
		"",
		prompt("~/notes", "swb list --all | grep -c waiting"),
		"3",
		prompt("~/notes", "kubectl get pods -n backup-system"),
		"NAME                                  READY   STATUS    RESTARTS   AGE",
		"backup-operator-6f9c7d5b8-xk2lp       1/1     \x1b[38;5;114mRunning\x1b[0m   0          41m",
		"minio-0                               1/1     \x1b[38;5;114mRunning\x1b[0m   0          3d",
		"postgres-orders-0                     1/1     \x1b[38;5;114mRunning\x1b[0m   0          3d",
		prompt("~/notes", "git status --short"),
		"\x1b[38;5;174m M\x1b[0m today.md",
		prompt("~/notes", "git commit -qam \"standup notes\" && git push -q"),
		prompt("~/notes", "docker ps --format '{{.Names}}\\t{{.Status}}'"),
		"redis-payments     Up 3 hours",
		"postgres-billing   Up 3 hours",
		"kind-control-plane Up 2 days",
		prompt("~/notes", "df -h ~ | tail -1"),
		"/dev/nvme0n1p2  915G  402G  467G  47% /home",
		prompt("~/notes", ""),
	}
	if len(lines) > rows {
		lines = lines[len(lines)-rows:]
	}
	for len(lines) < rows {
		lines = append(lines, "")
	}
	return lines
}

// newAgent is the screen of the agent that the demo starts, before and after its first prompt.
func newAgent(cols, rows int, task string) []string {
	t := term{cols: cols, rows: rows, dir: "~/src/invoice-service", branch: "main"}
	box := func(s string) string {
		return "│ " + s + strings.Repeat(" ", max(56-ansi.StringWidth(s), 0)) + " │"
	}
	welcome := []string{
		"╭" + strings.Repeat("─", 58) + "╮",
		box("✻ Welcome!"),
		box(""),
		box("  cwd: ~/src/invoice-service"),
		"╰" + strings.Repeat("─", 58) + "╯",
		"",
		" Tips for getting started:",
		"",
		" 1. Ask for a change, a review or an explanation of the code",
		" 2. Describe the result you want; the agent plans the steps",
		" 3. Be as specific as you would be with another engineer",
		"",
	}
	if task == "" {
		return t.fresh("", welcome)
	}
	return t.fresh("Scaffolding… (34s · ↓ 1.8k tokens · esc to interrupt)",
		welcome,
		you(task),
		todos("☒ Look at the layout and the build of billing-api",
			"◼ Create the Maven project with the same parent and plugins",
			"☐ Add the application, the invoice package and a health endpoint",
			"☐ Copy the CI workflow and adapt the module names",
			"☐ Build and run the tests"),
		tool("Read", "../billing-api/pom.xml", "Read 164 lines"),
		tool("Bash", "ls ../billing-api/src/main/java/billing", "InvoiceCalculator.java  LineItem.java  api  pdf  persistence"),
		tool("Write", "pom.xml", "Wrote 118 lines to pom.xml"),
		tool("Write", "src/main/java/invoice/InvoiceServiceApplication.java", "Wrote 12 lines to src/main/java/invoice/InvoiceServiceApplication.java"),
	)
}

// earlier holds a task that each agent finished before its current one, by directory.
var earlier = map[string][][]string{
	"~/src/k8s-operator": {
		you("Why does the operator restart every few hours?"),
		tool("Bash", "kubectl -n backup-system describe pod -l app=backup-operator | grep -A3 'Last State'",
			"    Last State:     Terminated",
			"      Reason:       OOMKilled",
			"      Exit Code:    137"),
		tool("Bash", "go tool pprof -top -nodecount=3 heap.pprof",
			"      flat  flat%   sum%        cum   cum%",
			"  301.4MB 71.02% 71.02%   301.4MB 71.02%  sigs.k8s.io/controller-runtime/pkg/cache.(*informerCache).List",
			"   61.2MB 14.42% 85.44%    61.2MB 14.42%  encoding/json.(*decodeState).literalStore"),
		say("The cache holds every Secret of the cluster. Restricting it to the labelled Secrets of the backups",
			"brings the heap from 420 MB down to 38 MB."),
		edit("cmd/main.go", "Updated cmd/main.go with 3 additions",
			d(64, "+", "Cache: cache.Options{ByObject: map[client.Object]cache.ByObject{"),
			d(65, "+", "	&corev1.Secret{}: {Label: labels.SelectorFromSet(labels.Set{\"backup.acme.io/managed\": \"true\"})},"),
			d(66, "+", "}},")),
		tool("Bash", "make deploy IMG=registry.acme.io/backup-operator:0.9.2", "deployment.apps/backup-operator configured"),
		say("Deployed 0.9.2; the pod has been running for 40 minutes with 41 MB."),
	},
	"~/src/spring-batch": {
		you("Count the settled payments of each run and export it as a metric."),
		tool("Read", "src/main/java/batch/SettlementWriter.java", "Read 77 lines"),
		edit("src/main/java/batch/SettlementWriter.java", "Updated src/main/java/batch/SettlementWriter.java with 2 additions",
			d(41, " ", "repository.saveAll(chunk.getItems());"),
			d(42, "+", "registry.counter(\"settlement.payments\", \"run\", runId).increment(chunk.size());")),
		tool("Bash", "./gradlew test", "BUILD SUCCESSFUL in 1m 09s"),
		say("The metric settlement.payments counts the payments of each run, with the run id as tag."),
	},
	"~/src/web-frontend": {
		you("Show the health of the backends on the status page."),
		tool("Bash", "curl -s localhost:8080/healthz | jq -c '.[]'",
			"{\"backend\":\"orders\",\"status\":\"SERVING\"}",
			"{\"backend\":\"payments\",\"status\":\"SERVING\"}",
			"{\"backend\":\"search\",\"status\":\"NOT_SERVING\"}"),
		edit("src/status/StatusPage.tsx", "Updated src/status/StatusPage.tsx with 4 additions",
			d(27, "+", "{health.map((b) => ("),
			d(28, "+", "  <Badge key={b.backend} tone={b.status === \"SERVING\" ? \"ok\" : \"down\"}>{b.backend}</Badge>"),
			d(29, "+", "))}")),
		tool("Bash", "npm test -- status", "✓ src/status/StatusPage.test.tsx (3 tests) 22ms"),
		say("The status page shows a badge per backend now; search is red at the moment."),
	},
	"~/work/legacy-erp": {
		you("Port the customer copybook CUSTOMER.cpy to a Java record."),
		tool("Read", "cobol/copybooks/CUSTOMER.cpy", "Read 31 lines"),
		tool("Write", "src/main/java/erp/customer/Customer.java", "Wrote 41 lines to src/main/java/erp/customer/Customer.java"),
		tool("Bash", "./mvnw -q test -Dtest=CustomerLayoutTest", "Tests run: 8, Failures: 0, Errors: 0, Skipped: 0"),
		say("Customer maps all 8 fields; CUST-NAME is trimmed, since COBOL pads it with spaces to 40 characters."),
	},
	"~/work/db-migrations": {
		you("Store the lead time of each supplier in days."),
		tool("Write", "sql/V41__supplier_lead_time.sql", "Wrote 4 lines to sql/V41__supplier_lead_time.sql"),
		tool("Bash", "cat sql/V41__supplier_lead_time.sql",
			"alter table stock.supplier",
			"    add column lead_time_days integer not null default 7",
			"    check (lead_time_days between 0 and 120);"),
		tool("Bash", "flyway -environment=dev migrate",
			"Successfully applied 1 migration to schema \"stock\", now at version v41 (execution time 00:00.052s)"),
		say("V41 adds lead_time_days with a default of 7 days for the existing suppliers."),
		you("How long would V41 lock the supplier table in production?"),
		tool("Bash", "psql \"$PROD_RO\" -c 'select count(*) from stock.supplier'", " count", "-------", "  2318"),
		say("Only briefly: the table has 2,318 rows, and adding a column with a constant default does not",
			"rewrite it in PostgreSQL 16. The check runs once over the rows, which takes milliseconds."),
	},
	"~/ml/eval": {
		you("Load the judged queries of last week and check them for duplicates."),
		tool("Bash", "python -m eval.datasets --week 2026-48 --check",
			"loaded 18,977 judged queries",
			"duplicates: 577 (same query and same judgments)",
			"conflicts:  41 (same query, different judgments)",
			"kept 18,400 queries in data/judged-2026-48.parquet"),
		say("577 duplicates are removed. The 41 conflicts are in data/conflicts-2026-48.csv; I left them out",
			"of the evaluation until someone judges them again."),
		tool("Bash", "python -m eval.datasets --stats data/judged-2026-48.parquet",
			"queries   18,400",
			"judged    412,903 documents, 22.4 per query",
			"relevant  31.7 % of the judged documents"),
		say("The set is comparable to the weeks before: 22 judged documents per query, a third of them relevant."),
	},
	"~/src/grpc-gateway": {
		you("Log the backend and the latency of every proxied call."),
		edit("internal/proxy/interceptor.go", "Updated internal/proxy/interceptor.go with 4 additions",
			d(33, " ", "resp, err := invoker(ctx, method, req, reply, cc, opts...)"),
			d(34, "+", "log.InfoContext(ctx, \"proxied\", \"backend\", backendOf(cc), \"method\", method,"),
			d(35, "+", "	\"latency\", time.Since(start), \"code\", status.Code(err))")),
		tool("Bash", "go test ./internal/proxy/...", "ok  	github.com/acme/grpc-gateway/internal/proxy	0.618s"),
		say("Every proxied call logs its backend, method, latency and status code at info level."),
	},
	"~/src/inventory-svc": {
		you("Why does GET /stock/{sku} take 800 ms?"),
		tool("Bash", "curl -s -o /dev/null -w '%{time_total}\\n' localhost:8081/stock/SKU-10442", "0.812"),
		tool("Read", "src/main/java/shop/stock/StockController.java", "Read 64 lines"),
		say("Every request asks all three warehouses one after another. Asking them in parallel and caching",
			"the answer for five seconds should be enough."),
		edit("src/main/java/shop/stock/StockService.java", "Updated src/main/java/shop/stock/StockService.java with 3 additions and 1 removal",
			d(48, "-", "return warehouses.stream().mapToInt(w -> w.onHand(sku)).sum();"),
			d(48, "+", "return cache.get(sku, k -> warehouses.parallelStream()"),
			d(49, "+", "        .mapToInt(w -> w.onHand(k))"),
			d(50, "+", "        .sum());")),
		tool("Bash", "./gradlew test", "BUILD SUCCESSFUL in 48s"),
		tool("Bash", "curl -s -o /dev/null -w '%{time_total}\\n' localhost:8081/stock/SKU-10442", "0.214"),
		say("214 ms instead of 812 ms for the first request, and 3 ms from the cache."),
	},
	"~/ml/ranker": {
		you("Prepare the November clicks for training: remove duplicate sessions and bots."),
		tool("Bash", "python prep.py --month 2026-11 --dedupe --drop-bots",
			"read      48,912,330 clicks",
			"dupes     -5,104,877 (repeated sessions)",
			"bots      -2,574,345 (user agents and request rates)",
			"wrote     41,233,108 clicks to data/clicks-2026-11.parquet"),
		say("41.2 million clicks remain. Most of the bots come from two monitoring services that the old",
			"filter did not know; they are in the block list now."),
		tool("Bash", "du -sh data/clicks-2026-11.parquet", "3.1G	data/clicks-2026-11.parquet"),
		say("The data is ready for training."),
	},
}
