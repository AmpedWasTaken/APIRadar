// Parse supplied source text only. Never load a target project's modules.
"use strict";
const fs = require("node:fs");
const path = require("node:path");
const compiler = process.argv[1];
if (!path.isAbsolute(compiler)) throw new Error("absolute compiler path required");
const ts = require(compiler);
const input = JSON.parse(fs.readFileSync(0, "utf8"));
const sourceLabel = "script-source-reference";
const methods = new Set(["GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"]);
const limit = 10000;
let total = 0;

function literal(node) {
  if (node && (ts.isStringLiteral(node) || ts.isNoSubstitutionTemplateLiteral(node))) return node.text;
  return undefined;
}

function propertyName(node) {
  if (!node) return undefined;
  if (ts.isIdentifier(node) || ts.isStringLiteral(node)) return node.text;
  return undefined;
}

function properties(node) {
  if (!node || !ts.isObjectLiteralExpression(node)) return null;
  const result = new Map();
  for (const prop of node.properties) {
    if (!ts.isPropertyAssignment(prop)) return null;
    const name = propertyName(prop.name);
    if (!name || result.has(name)) return null;
    result.set(name, prop.initializer);
  }
  return result;
}

function methodOf(value) {
  const name = literal(value)?.toUpperCase();
  return methods.has(name) ? name : "UNKNOWN";
}

function kind(node) {
  if (!node) return "";
  if (literal(node) !== undefined) return "string";
  if (ts.isNumericLiteral(node)) return "number";
  if (node.kind === ts.SyntaxKind.TrueKeyword || node.kind === ts.SyntaxKind.FalseKeyword) return "boolean";
  if (node.kind === ts.SyntaxKind.NullKeyword) return "null";
  if (ts.isObjectLiteralExpression(node)) return "object";
  if (ts.isArrayLiteralExpression(node)) return "array";
  return "";
}

function objectFields(node, location, output, prefix = "", depth = 0) {
  if (depth > 8 || output.length >= 256) return;
  if (!node || !ts.isObjectLiteralExpression(node)) return;
  // Known explicit names remain useful even when an object also has a
  // spread or a computed property. Never guess the unknown names.
  const props = new Map();
  for (const prop of node.properties) {
    if (ts.isPropertyAssignment(prop)) {
      const name = propertyName(prop.name);
      if (name) props.set(name, prop.initializer);
    } else if (ts.isShorthandPropertyAssignment(prop)) {
      props.set(prop.name.text, undefined);
    }
    if (props.size >= 256) break;
  }
  for (const [name, value] of props) {
    if (output.length >= 256) break;
    const key = prefix ? prefix + "." + name : name;
    output.push({name: key, in: location, type: kind(value), source: sourceLabel});
    if (location === "body") objectFields(value, location, output, key, depth + 1);
  }
}

function fetchBody(node) {
  if (!node || !ts.isCallExpression(node) || node.arguments.length !== 1) return undefined;
  const callee = node.expression;
  if (ts.isPropertyAccessExpression(callee) &&
      ts.isIdentifier(callee.expression) && callee.expression.text === "JSON" &&
      callee.name.text === "stringify") return node.arguments[0];
  return undefined;
}

function isClient(node, checker, name) {
  if (!ts.isIdentifier(node)) return false;
  const symbol = checker.getSymbolAtLocation(node);
  if (!symbol) return node.text === name;
  if (name !== "axios") return false;
  return (symbol.declarations || []).some(decl =>
    ts.isImportClause(decl) && !!decl.name && literal(decl.parent.moduleSpecifier) === "axios");
}

function typeLabel(type) {
  if (type.isUnion()) {
    const labels = type.types.map(typeLabel);
    if (labels.some(label => !label)) return "";
    return [...new Set(labels)].sort().join("|");
  }
  if (type.flags & ts.TypeFlags.StringLike) return "string";
  if (type.flags & ts.TypeFlags.NumberLike) return "number";
  if (type.flags & ts.TypeFlags.BooleanLike) return "boolean";
  if (type.flags & ts.TypeFlags.Null) return "null";
  if (type.flags & ts.TypeFlags.Undefined) return "undefined";
  if (type.flags & ts.TypeFlags.Object) return "object";
  return "";
}

function typedFields(node, checker, output) {
  if (!node || !ts.isIdentifier(node)) return;
  const symbol = checker.getSymbolAtLocation(node);
  const decl = symbol?.valueDeclaration;
  if (!decl || !ts.isVariableDeclaration(decl) || !decl.type) return;
  if (!ts.isTypeReferenceNode(decl.type) && !ts.isTypeLiteralNode(decl.type)) return;
  const active = new Set();
  
  let visits = 0;

  function walk(type, prefix, depth) {
    if (depth > 8 || active.has(type) || output.length >= 256 || visits >= 1024) return;
    if (type.isUnion()) return;
    active.add(type);
    for (const prop of checker.getPropertiesOfType(type)) {
      if (output.length >= 256 || visits++ >= 1024) break;
      const field = prop.declarations?.find(d => ts.isPropertySignature(d) && allowedTrees.has(d.getSourceFile()));
      if (!field) continue;
      const name = propertyName(field.name);
      if (!name) continue;
      const key = prefix ? prefix + "." + name : name;
      const fieldType = checker.getTypeOfSymbolAtLocation(prop, field);
      const array = ts.isArrayTypeNode(field.type) || ts.isTupleTypeNode(field.type);
      output.push({name: key, in: "body", type: array ? "array" : typeLabel(fieldType),
        required: !field.questionToken, source: "script-type-reference"});
      if (!array && fieldType.flags & ts.TypeFlags.Object) walk(fieldType, key, depth + 1);
    }
    active.delete(type);
  }
  walk(checker.getTypeFromTypeNode(decl.type), "", 0);
}

function extract(node, checker) {
  const args = node.arguments;
  const expr = node.expression;
  let target, method = "UNKNOWN", options, body;
  if (isClient(expr, checker, "fetch")) {
    target = literal(args[0]);
    options = properties(args[1]);
    if (args.length === 1) method = "GET";
    else if (options) method = options.has("method") ? methodOf(options.get("method")) : "GET";
    body = fetchBody(options?.get("body"));
  } else if (isClient(expr, checker, "axios")) {
    options = properties(args[0]);
    target = literal(options?.get("url"));
    if (options) method = options.has("method") ? methodOf(options.get("method")) : "GET";
    body = options?.get("data");
  } else if (ts.isPropertyAccessExpression(expr) &&
      isClient(expr.expression, checker, "axios")) {
    const member = expr.name.text;
    if (member === "request") {
      options = properties(args[0]);
      target = literal(options?.get("url"));
      if (options) method = options.has("method") ? methodOf(options.get("method")) : "GET";
      body = options?.get("data");
    } else {
      method = member.toUpperCase();
      if (!methods.has(method)) return;
      target = literal(args[0]);
      if (["POST", "PUT", "PATCH"].includes(method)) {
        body = args[1];
        options = properties(args[2]);
      } else {
        options = properties(args[1]);
        body = options?.get("data");
      }
    }
  } else return;
  if (!target || !target.startsWith("/") || target.startsWith("//") ||
      /[\\#\s\x00-\x1f]/.test(target)) return;
  const index = target.indexOf("?");
  const route = index < 0 ? target : target.slice(0, index);
  const fields = [];
  if (index >= 0) {
    for (const name of new URLSearchParams(target.slice(index + 1)).keys()) {
      if (fields.length >= 256) break;
      fields.push({name, in: "query", source: sourceLabel});
    }
  }
  objectFields(options?.get("params"), "query", fields);
  objectFields(options?.get("headers"), "header", fields);
  objectFields(body, "body", fields);
  typedFields(body, checker, fields);
  return {method, path: route, evidence: [sourceLabel], parameters: fields};
}

// Every source file lives in a virtual project. The compiler host has no
// filesystem access, package resolution, configuration loading or emit.
const root = "/apiradar-input/";
const files = new Map();
const allowedTrees = new Set();
function virtualName(file) {
  return root + file.replaceAll("\\", "/");
}
for (const file of input) {
  const name = virtualName(file.file);
  const ext = path.extname(name).toLowerCase();
  const scriptKind = ext === ".tsx" ? ts.ScriptKind.TSX :
    ext === ".jsx" ? ts.ScriptKind.JSX :
    [".ts", ".mts", ".cts"].includes(ext) ? ts.ScriptKind.TS : ts.ScriptKind.JS;
  const tree = ts.createSourceFile(name, file.source, ts.ScriptTarget.Latest, true, scriptKind);
  if (!(tree.parseDiagnostics || []).length) {
    files.set(name, tree);
    allowedTrees.add(tree);
  }
  file.tree = tree;
}
const options = {
  noLib: true, noResolve: true, allowJs: true, strictNullChecks: true,
  target: ts.ScriptTarget.Latest, module: ts.ModuleKind.ESNext,
  jsx: ts.JsxEmit.Preserve, moduleDetection: ts.ModuleDetectionKind.Force
};
function resolveLocal(specifier, containingFile) {
  if (!specifier.startsWith("./") && !specifier.startsWith("../")) return undefined;
  const base = path.posix.resolve(path.posix.dirname(containingFile), specifier);
  if (!base.startsWith(root)) return undefined;
  const candidates = [base];
  for (const ext of [".ts", ".tsx", ".mts", ".cts", ".js", ".jsx", ".mjs", ".cjs"]) {
    candidates.push(base + ext, base + "/index" + ext);
  }
  if (base.endsWith(".js")) candidates.push(base.slice(0, -3) + ".ts", base.slice(0, -3) + ".tsx");
  const resolved = candidates.find(name => files.has(name));
  return resolved ? {resolvedFileName: resolved, isExternalLibraryImport: false} : undefined;
}
const host = {
  getSourceFile: name => files.get(name),
  getDefaultLibFileName: () => "",
  writeFile: () => { throw new Error("emit disabled"); },
  getCurrentDirectory: () => root,
  getDirectories: () => [],
  fileExists: name => files.has(name),
  readFile: name => files.get(name)?.text,
  getCanonicalFileName: name => name,
  useCaseSensitiveFileNames: () => true,
  getNewLine: () => "\n",
  resolveModuleNames: (names, containingFile) => names.map(name => resolveLocal(name, containingFile))
};
const program = ts.createProgram([...files.keys()], options, host);
const checker = program.getTypeChecker();

function routeMethods(tree) {
  const found = new Set();
  for (const statement of tree.statements) {
    if (!statement.modifiers?.some(mod => mod.kind === ts.SyntaxKind.ExportKeyword) ||
        statement.modifiers?.some(mod => mod.kind === ts.SyntaxKind.DefaultKeyword)) continue;
    if (ts.isFunctionDeclaration(statement) && statement.body && methods.has(statement.name?.text)) {
      found.add(statement.name.text);
    }
    if (ts.isVariableStatement(statement)) {
      for (const declaration of statement.declarationList.declarations) {
        if (ts.isIdentifier(declaration.name) && methods.has(declaration.name.text) &&
            declaration.initializer && (ts.isArrowFunction(declaration.initializer) ||
            ts.isFunctionExpression(declaration.initializer))) found.add(declaration.name.text);
      }
    }
  }
  return [...found].sort();
}

function analyze(file) {
  const tree = file.tree;
  const diagnostics = (tree.parseDiagnostics || []).length;
  if (diagnostics) {
    const issues = tree.parseDiagnostics.slice(0, 100).map(d => {
      const pos = tree.getLineAndCharacterOfPosition(d.start ?? 0);
      return {code: d.code, line: pos.line + 1, column: pos.character + 1};
    });
    return {diagnostics, issues, endpoints: []};
  }
  const endpoints = [];
  const stack = [tree];
  let visited = 0;
  while (stack.length && total < limit && visited < 500000) {
    const node = stack.pop();
    visited++;
    if (ts.isCallExpression(node)) {
      const entry = extract(node, checker);
      if (entry) {
        const pos = tree.getLineAndCharacterOfPosition(node.getStart(tree));
        entry.sources = [file.file + ":" + (pos.line + 1) + ":" + (pos.character + 1)];
        endpoints.push(entry);
        total++;
      }
    }
    const children = [];
    ts.forEachChild(node, child => { children.push(child); });
    for (let i = children.length - 1; i >= 0; i--) stack.push(children[i]);
  }
  return {diagnostics, endpoints, truncated: stack.length > 0,
    route_methods: file.route_exports ? routeMethods(tree) : []};
}

process.stdout.write(JSON.stringify(input.map(analyze)));
