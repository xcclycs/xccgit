#!/usr/bin/env python3
"""
parse_swagger.py - Parse Go source files for swagger annotations and generate
a Swagger 2.0 JSON spec file.

Usage: python3 build/parse_swagger.py
Output: templates/swagger/v1_json.tmpl
"""

import json
import logging
import os
import re
import sys
from collections import OrderedDict

logging.basicConfig(
    level=logging.INFO,
    format="%(levelname)s: %(message)s",
)
log = logging.getLogger(__name__)

PROJECT_ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
BASE_INPUT = os.path.join(PROJECT_ROOT, "templates", "swagger", "v1_input.json")
OUTPUT_FILE = os.path.join(PROJECT_ROOT, "templates", "swagger", "v1_json.tmpl")

SCAN_DIRS = [
    os.path.join(PROJECT_ROOT, "routers", "api", "v1"),
    os.path.join(PROJECT_ROOT, "modules", "structs"),
    os.path.join(PROJECT_ROOT, "modules", "commitstatus"),
    os.path.join(PROJECT_ROOT, "services", "context"),
]

GO_TYPE_MAP = {
    "string": {"type": "string"},
    "int": {"type": "integer", "format": "int64"},
    "int8": {"type": "integer", "format": "int64"},
    "int16": {"type": "integer", "format": "int64"},
    "int32": {"type": "integer", "format": "int64"},
    "int64": {"type": "integer", "format": "int64"},
    "uint": {"type": "integer", "format": "int64"},
    "uint8": {"type": "integer", "format": "int64"},
    "uint16": {"type": "integer", "format": "int64"},
    "uint32": {"type": "integer", "format": "int64"},
    "uint64": {"type": "integer", "format": "int64"},
    "float32": {"type": "number", "format": "float"},
    "float64": {"type": "number", "format": "double"},
    "bool": {"type": "boolean"},
    "byte": {"type": "string", "format": "byte"},
    "rune": {"type": "string"},
    "time.Time": {"type": "string", "format": "date-time"},
}


def find_go_files(directory):
    """Recursively find all .go files in a directory."""
    go_files = []
    for root, dirs, files in os.walk(directory):
        for f in files:
            if f.endswith(".go"):
                go_files.append(os.path.join(root, f))
    return go_files


def read_file(filepath):
    """Read a file and return its content."""
    try:
        with open(filepath, "r", encoding="utf-8") as f:
            return f.read()
    except Exception as e:
        log.error("Error reading %s: %s", filepath, e)
        return ""


def strip_comment_prefix(line):
    """Remove the '//' prefix from a comment line, preserving indentation."""
    if "//" in line:
        idx = line.find("//")
        rest = line[idx + 2:]
        if rest.startswith(" "):
            rest = rest[1:]
        elif rest.startswith("\t"):
            rest = rest[1:]
        return rest.rstrip()
    return line.strip()


def parse_go_type(type_str):
    """Convert a Go type string to a Swagger type representation."""
    type_str = type_str.strip()

    if type_str in ("any", "interface{}", "interface {}"):
        return {}

    if type_str == "struct{}" or type_str == "struct {}":
        return {"type": "object"}

    if type_str in GO_TYPE_MAP:
        return GO_TYPE_MAP[type_str]

    if type_str.startswith("[]"):
        inner = type_str[2:].strip()
        items = parse_go_type(inner)
        if "$ref" in items:
            return {"type": "array", "items": items}
        return {"type": "array", "items": items}

    if type_str.startswith("*"):
        inner = type_str[1:].strip()
        return parse_go_type(inner)

    if type_str.startswith("map["):
        return {"type": "object"}

    ref_name = type_str.split(".")[-1] if "." in type_str else type_str
    return {"$ref": "#/definitions/" + ref_name}


def parse_operation_yaml(yaml_lines):
    """Parse YAML-like content from swagger:operation annotations.

    Supports top-level keys (summary, produces, parameters, responses, etc.)
    Returns a dict with the parsed content.
    """
    result = {}
    if not yaml_lines:
        return result

    processed_lines = []
    for l in yaml_lines:
        processed_lines.append(l.rstrip())

    i = 0
    while i < len(processed_lines):
        line = processed_lines[i]
        stripped = line.strip()

        if not stripped or stripped == "---":
            i += 1
            continue

        if ":" in stripped and not stripped.startswith("-"):
            key, _, val = stripped.partition(":")
            key = key.strip()
            val = val.strip()

            if val:
                result[key] = val
                i += 1
            else:
                i += 1
                child_lines = []
                while i < len(processed_lines):
                    next_line = processed_lines[i]
                    next_stripped = next_line.strip()
                    if not next_stripped:
                        i += 1
                        continue
                    leading = next_line[:len(next_line) - len(next_line.lstrip())]
                    if ":" in next_stripped and not next_stripped.startswith('-') and not next_stripped.startswith('"'):
                        nk, _, _ = next_stripped.partition(":")
                        nk = nk.strip()
                        if not leading and nk and nk[0].isalpha():
                            break
                    child_lines.append(next_line)
                    i += 1

                if key == "parameters":
                    result["parameters"] = parse_parameters_block(child_lines)
                elif key == "responses":
                    result["responses"] = parse_responses_block(child_lines)
                elif key == "produces":
                    result["produces"] = parse_string_list(child_lines)
                elif key == "consumes":
                    result["consumes"] = parse_string_list(child_lines)
                elif key == "security":
                    result["security"] = child_lines
                else:
                    if child_lines:
                        result[key] = "\n".join(
                            l.strip() for l in child_lines
                        )
                    else:
                        result[key] = ""
        else:
            i += 1

    return result


def try_parse_inline_json(val):
    """Try to parse a string value as JSON. Returns parsed object or None."""
    if not val or not val.startswith('{'):
        return None
    try:
        return json.loads(val)
    except (json.JSONDecodeError, ValueError):
        return None


def parse_parameters_block(lines):
    """Parse parameters from operation YAML."""
    params = []
    i = 0
    while i < len(lines):
        line = lines[i]
        stripped = line.strip()
        if stripped.startswith("- name:"):
            param = {}
            name_val = stripped[len("- name:"):].strip()
            param["name"] = name_val
            i += 1
            while i < len(lines):
                p_line = lines[i]
                p_stripped = p_line.strip()
                if p_stripped.startswith("- name:") or not p_stripped:
                    break
                if ":" in p_stripped:
                    key, _, val = p_stripped.partition(":")
                    key = key.strip()
                    val = val.strip()
                    if key == "in":
                        param["in"] = val
                    elif key == "description":
                        param["description"] = val
                    elif key == "type":
                        param["type"] = val
                    elif key == "format":
                        param["format"] = val
                    elif key == "required" and val:
                        param["required"] = val.lower() == "true"
                    elif key == "schema":
                        if val:
                            schema_parsed = try_parse_inline_json(val)
                            if schema_parsed is not None:
                                param["schema"] = schema_parsed
                            else:
                                param["schema"] = val
                            i += 1
                            continue
                        else:
                            schema_obj = {}
                            i += 1
                            while i < len(lines):
                                s_line = lines[i]
                                s_stripped = s_line.strip()
                                if not s_stripped:
                                    i += 1
                                    continue
                                if ":" in s_stripped:
                                    s_key, _, s_val = s_stripped.partition(":")
                                    s_key = s_key.strip().strip('"')
                                    s_val = s_val.strip().strip('"')
                                    if s_key == "$ref":
                                        schema_obj["$ref"] = s_val
                                    elif s_key == "type":
                                        schema_obj["type"] = s_val
                                    elif s_key == "format":
                                        schema_obj["format"] = s_val
                                    elif s_key == "items":
                                        items_obj = {}
                                        i += 1
                                        while i < len(lines):
                                            i_line = lines[i]
                                            i_stripped = i_line.strip()
                                            if not i_stripped:
                                                i += 1
                                                continue
                                            if ":" in i_stripped:
                                                i_key, _, i_val = i_stripped.partition(":")
                                                i_key = i_key.strip().strip('"')
                                                i_val = i_val.strip().strip('"')
                                                if i_key == "$ref":
                                                    items_obj["$ref"] = i_val
                                                elif i_key == "type":
                                                    items_obj["type"] = i_val
                                                elif i_key == "format":
                                                    items_obj["format"] = i_val
                                            i += 1
                                        schema_obj["items"] = items_obj
                                i += 1
                            param["schema"] = schema_obj
                        continue
                i += 1
            if param:
                params.append(param)
        else:
            i += 1
    return params


def parse_responses_block(lines):
    """Parse responses from operation YAML."""
    responses = OrderedDict()
    i = 0
    while i < len(lines):
        line = lines[i]
        stripped = line.strip()
        if stripped.startswith('"') and ":" in stripped:
            code_match = re.match(r'"(\w+)":', stripped)
            if code_match:
                code = code_match.group(1)
                resp = OrderedDict()
                i += 1
                while i < len(lines):
                    r_line = lines[i]
                    r_stripped = r_line.strip()
                    if not r_stripped:
                        i += 1
                        continue
                    if r_stripped.startswith('"') and ":" in r_stripped and not r_stripped.startswith('"$'):
                        next_code = re.match(r'"(\w+)":', r_stripped)
                        if next_code:
                            break
                    if ":" in r_stripped:
                        key, _, val = r_stripped.partition(":")
                        key = key.strip().strip('"')
                        val = val.strip().strip('"')
                        if key == "$ref":
                            resp["$ref"] = val
                        elif key == "description":
                            resp["description"] = val
                        elif key == "schema":
                            schema_obj = {}
                            i += 1
                            while i < len(lines):
                                s_line = lines[i]
                                s_stripped = s_line.strip()
                                if not s_stripped:
                                    i += 1
                                    continue
                                if ":" in s_stripped:
                                    s_key, _, s_val = s_stripped.partition(":")
                                    s_key = s_key.strip().strip('"')
                                    s_val = s_val.strip().strip('"')
                                    if s_key == "$ref":
                                        schema_obj["$ref"] = s_val
                                    elif s_key == "type":
                                        schema_obj["type"] = s_val
                                    elif s_key == "format":
                                        schema_obj["format"] = s_val
                                    elif s_key == "items":
                                        items_obj = {}
                                        i += 1
                                        while i < len(lines):
                                            i_line = lines[i]
                                            i_stripped = i_line.strip()
                                            if not i_stripped:
                                                i += 1
                                                continue
                                            if ":" in i_stripped:
                                                i_key, _, i_val = i_stripped.partition(":")
                                                i_key = i_key.strip().strip('"')
                                                i_val = i_val.strip().strip('"')
                                                if i_key == "$ref":
                                                    items_obj["$ref"] = i_val
                                                elif i_key == "type":
                                                    items_obj["type"] = i_val
                                                elif i_key == "format":
                                                    items_obj["format"] = i_val
                                            i += 1
                                        schema_obj["items"] = items_obj
                                i += 1
                            resp["schema"] = schema_obj
                            continue
                    i += 1
                    continue
                responses[code] = resp
            else:
                i += 1
        else:
            i += 1
    return responses


def parse_string_list(lines):
    """Parse a YAML list of strings (e.g., produces, consumes)."""
    result = []
    for line in lines:
        stripped = line.strip()
        if stripped.startswith("- "):
            result.append(stripped[2:].strip())
    return result


def parse_meta(content):
    """Parse swagger:meta annotation from file content.

    The swagger:meta annotation appears at the end of a comment block.
    The meta content (Schemes, License, Consumes, Produces, Security,
    SecurityDefinitions) is in the comment lines BEFORE the marker.
    """
    meta = {}
    lines = content.split("\n")

    for i, line in enumerate(lines):
        stripped = line.strip()
        if "swagger:meta" in stripped:
            comment_lines_before = []
            j = i - 1
            while j >= 0:
                prev = lines[j]
                prev_stripped = prev.strip()
                if prev_stripped.startswith("//"):
                    comment_lines_before.insert(0, strip_comment_prefix(prev))
                    j -= 1
                elif prev_stripped == "":
                    j -= 1
                else:
                    break

            if comment_lines_before:
                meta = parse_meta_content(comment_lines_before)
            break

    return meta


def parse_meta_content(lines):
    """Parse the meta comment content into a dict.

    Lines have had '//' prefix removed but retain their original indentation
    (tabs converted to spaces).
    """
    result = {}
    i = 0
    while i < len(lines):
        line = lines[i]
        stripped = line.strip()

        if not stripped:
            i += 1
            continue

        if stripped.startswith("Schemes:") or stripped.startswith("schemes:"):
            val = stripped.split(":", 1)[1].strip()
            result["schemes"] = [s.strip() for s in val.split(",")]
            i += 1
        elif stripped.startswith("License:") or stripped.startswith("license:"):
            val = stripped.split(":", 1)[1].strip()
            parts = val.split()
            lic = {"name": parts[0]}
            if len(parts) > 1:
                lic["url"] = " ".join(parts[1:])
            result["license"] = lic
            i += 1
        elif stripped.startswith("Consumes:") or stripped.startswith("consumes:"):
            i += 1
            items = []
            while i < len(lines):
                l = lines[i]
                l_stripped = l.strip()
                if l_stripped.startswith("- "):
                    items.append(l_stripped[2:].strip())
                    i += 1
                elif l_stripped and not l.startswith((" ", "\t")):
                    break
                else:
                    i += 1
            result["consumes"] = items
        elif stripped.startswith("Produces:") or stripped.startswith("produces:"):
            i += 1
            items = []
            while i < len(lines):
                l = lines[i]
                l_stripped = l.strip()
                if l_stripped.startswith("- "):
                    items.append(l_stripped[2:].strip())
                    i += 1
                elif l_stripped and not l.startswith((" ", "\t")):
                    break
                else:
                    i += 1
            result["produces"] = items
        elif stripped.startswith("Security:") or stripped.startswith("security:"):
            i += 1
            sec_list = []
            while i < len(lines):
                l = lines[i]
                l_stripped = l.strip()
                if not l_stripped:
                    i += 1
                    continue
                if l_stripped.startswith("- "):
                    sec_name = l_stripped[2:].strip()
                    if sec_name.endswith(":"):
                        sec_name = sec_name[:-1].strip()
                    sec_list.append({sec_name: []})
                    i += 1
                elif l.startswith((" ", "\t")):
                    i += 1
                else:
                    break
            if sec_list:
                result["security"] = sec_list
        elif stripped.startswith("SecurityDefinitions:") or stripped.startswith("securityDefinitions:"):
            i += 1
            sec_defs = OrderedDict()
            current_def = None
            while i < len(lines):
                l = lines[i]
                l_stripped = l.strip()
                if not l_stripped:
                    i += 1
                    continue
                if l.startswith((" ", "\t")):
                    if current_def and ":" in l_stripped:
                        dk, _, dv = l_stripped.partition(":")
                        dk = dk.strip()
                        dv = dv.strip()
                        if dk and dv:
                            sec_defs[current_def][dk] = dv
                    i += 1
                elif l_stripped.endswith(":") and not l_stripped.startswith("-"):
                    current_def = l_stripped[:-1].strip()
                    sec_defs[current_def] = OrderedDict()
                    i += 1
                else:
                    break
            if sec_defs:
                result["securityDefinitions"] = sec_defs
        else:
            i += 1

    return result


def parse_operations(content, filepath):
    """Parse swagger:operation annotations from file content."""
    operations = []
    lines = content.split("\n")

    i = 0
    while i < len(lines):
        line = lines[i]
        stripped = line.strip()

        match = re.match(
            r"//\s*swagger:operation\s+(\w+)\s+(\S+)\s*(\S+)?\s*(\S+)?",
            stripped,
        )
        if match:
            method = match.group(1).upper()
            path = match.group(2)
            tag = match.group(3) if match.group(3) else ""
            operation_id = match.group(4) if match.group(4) else ""

            i += 1

            yaml_lines = []
            while i < len(lines):
                y_line = lines[i]
                y_stripped = y_line.strip()
                if y_stripped.startswith("//"):
                    comment_content = strip_comment_prefix(y_line)
                    yaml_lines.append(comment_content)
                    i += 1
                elif y_stripped == "":
                    if yaml_lines:
                        yaml_lines.append("")
                    i += 1
                else:
                    break

            yaml_content = parse_operation_yaml(yaml_lines)

            op = {
                "method": method,
                "path": path,
                "tag": tag,
                "operation_id": operation_id,
                "yaml": yaml_content,
            }
            operations.append(op)
        else:
            i += 1

    return operations


def parse_responses(content, filepath):
    """Parse swagger:response annotations from file content.

    Returns a list of response definitions with their body types and
    additional header fields.
    """
    responses = []
    lines = content.split("\n")

    i = 0
    while i < len(lines):
        line = lines[i]
        stripped = line.strip()

        match = re.match(r"//\s*swagger:response\s+(\w+)", stripped)
        if match:
            response_name = match.group(1)

            description = ""
            j = i - 1
            while j >= 0:
                prev = lines[j]
                prev_stripped = prev.strip()
                if prev_stripped.startswith("//"):
                    candidate = strip_comment_prefix(prev).strip()
                    if candidate and not candidate.startswith("swagger:") and not candidate.startswith("---"):
                        description = candidate
                        break
                    j -= 1
                elif prev_stripped == "":
                    j -= 1
                else:
                    break

            i += 1

            comment_lines = []
            struct_lines = []
            in_struct = False
            brace_depth = 0

            while i < len(lines):
                l = lines[i]
                l_stripped = l.strip()
                if l_stripped.startswith("//"):
                    if not in_struct:
                        comment_lines.append(strip_comment_prefix(l))
                    i += 1
                elif l_stripped.startswith("type ") and "struct" in l_stripped:
                    in_struct = True
                    struct_lines.append(l_stripped)
                    brace_depth = l_stripped.count("{") - l_stripped.count("}")
                    i += 1
                    if brace_depth <= 0:
                        break
                elif in_struct:
                    struct_lines.append(l_stripped)
                    brace_depth += l_stripped.count("{") - l_stripped.count("}")
                    i += 1
                    if brace_depth <= 0:
                        break
                else:
                    i += 1

            body_type = None
            header_fields = []
            all_fields = []

            for sl in struct_lines:
                if "Body" in sl and 'json:"body"' in sl:
                    body_match = re.search(r'Body\s+(\S+)\s+`', sl)
                    if body_match:
                        body_type = body_match.group(1)
                    else:
                        body_match2 = re.search(r'Body\s+(\S+)', sl)
                        if body_match2:
                            body_type = body_match2.group(1).rstrip('`')
                elif 'json:"' in sl:
                    field_match = re.match(r'(\w+)\s+(\S+)\s+`json:"([^"]*)"`', sl)
                    if field_match:
                        fname = field_match.group(1)
                        ftype = field_match.group(2)
                        jname = field_match.group(3).split(",")[0]
                        if jname.upper().startswith("X-"):
                            header_fields.append({
                                "name": fname,
                                "type": ftype,
                                "json_name": jname,
                            })
                        else:
                            all_fields.append({
                                "name": fname,
                                "type": ftype,
                                "json_name": jname,
                            })

            if not description:
                for cl in comment_lines:
                    cl_s = cl.strip()
                    if cl_s and not cl_s.startswith("in:") and not cl_s.startswith("swagger:"):
                        description = cl_s
                        break

            resp_def = {
                "name": response_name,
                "body_type": body_type,
                "header_fields": header_fields,
                "fields": all_fields,
                "description": description,
            }
            responses.append(resp_def)
        else:
            i += 1

    return responses


def parse_struct_fields(comment_lines, type_line):
    """Parse struct fields from swagger:response or swagger:model annotations."""
    fields = []

    body_type = None
    body_name = "body"
    headers = []

    for cl in comment_lines:
        cl_stripped = cl.strip()
        if cl_stripped.startswith("in:body") or cl_stripped.startswith("in: body"):
            pass
        elif cl_stripped.startswith("in:"):
            pass

    if not type_line:
        return fields

    type_fields = re.findall(
        r'(\w+)\s+(\S+)\s+`json:"([^"]+)"`',
        type_line,
    )

    for field_name, field_type, json_tag in type_fields:
        if field_type == "Body":
            body_type = field_type
            continue

        json_name = json_tag.split(",")[0]
        if json_name == "body":
            body_type = field_type
            continue

        if json_name.startswith("X-") or json_name.startswith("x-"):
            headers.append(
                {
                    "name": field_name,
                    "type": field_type,
                    "json_name": json_name,
                    "description": "",
                }
            )
        else:
            fields.append(
                {
                    "name": field_name,
                    "type": field_type,
                    "json_name": json_name,
                    "description": "",
                }
            )

    return fields


def parse_response_body_type(content, struct_name):
    """Extract the body type from a swagger:response struct."""
    lines = content.split("\n")
    in_struct = False
    struct_fields = []

    struct_pattern = re.compile(r'^type\s+' + re.escape(struct_name) + r'\s+struct') if struct_name else None

    for i, line in enumerate(lines):
        stripped = line.strip()
        if stripped.startswith("type ") and "struct" in stripped and not struct_name:
            pass
        if struct_name and struct_pattern and struct_pattern.match(stripped):
            in_struct = True
            continue
        if in_struct and stripped == "}":
            break
        if in_struct and stripped and not stripped.startswith("//"):
            struct_fields.append(stripped)

    body_type = None
    for f in struct_fields:
        if "Body" in f and "json:\"body\"" in f:
            parts = f.split()
            for j, p in enumerate(parts):
                if p == "Body" and j + 1 < len(parts):
                    body_type = parts[j + 1].strip().rstrip("`")
                    break
            if not body_type:
                match = re.search(r"Body\s+(\S+)", f)
                if match:
                    body_type = match.group(1)

    return body_type


def parse_models(content):
    """Parse swagger:model annotations from file content."""
    models = []
    lines = content.split("\n")

    i = 0
    while i < len(lines):
        line = lines[i]
        stripped = line.strip()

        match = re.match(r"//\s*swagger:model\s*(\w+)?", stripped)
        if match:
            model_name = match.group(1) if match.group(1) else ""
            i += 1

            comment_lines = []
            struct_line = ""
            brace_depth = 0

            while i < len(lines):
                l = lines[i]
                l_stripped = l.strip()
                if l_stripped.startswith("//"):
                    comment_lines.append(strip_comment_prefix(l))
                    i += 1
                elif l_stripped.startswith("type ") and "struct" in l_stripped:
                    struct_line = l_stripped
                    brace_depth = 1
                    i += 1
                    while i < len(lines) and brace_depth > 0:
                        sl = lines[i]
                        brace_depth += sl.count("{") - sl.count("}")
                        i += 1
                    break
                else:
                    i += 1

            if struct_line:
                struct_name_match = re.match(
                    r"type\s+(\w+)\s+struct", struct_line
                )
                struct_name = struct_name_match.group(1) if struct_name_match else ""

                if not model_name:
                    model_name = struct_name

                model_def = {
                    "name": model_name,
                    "struct_name": struct_name,
                    "struct_line": struct_line,
                    "comment_lines": comment_lines,
                    "description": "",
                }

                for cl in comment_lines:
                    cl_s = cl.strip()
                    if cl_s:
                        model_def["description"] = cl_s
                        break

                models.append(model_def)
        else:
            i += 1

    return models


def parse_enums(content):
    """Parse swagger:enum annotations from file content."""
    enums = []
    lines = content.split("\n")

    i = 0
    while i < len(lines):
        line = lines[i]
        stripped = line.strip()

        match = re.match(r"//\s*swagger:enum\s+(\w+)", stripped)
        if match:
            enum_name = match.group(1)
            i += 1

            comment_lines = []
            type_def = ""
            const_values = []

            while i < len(lines):
                l = lines[i]
                l_stripped = l.strip()
                if l_stripped.startswith("//"):
                    comment_lines.append(strip_comment_prefix(l))
                    i += 1
                elif l_stripped.startswith("type "):
                    type_def = l_stripped
                    i += 1
                    break
                else:
                    i += 1

            while i < len(lines):
                l = lines[i]
                l_stripped = l.strip()
                if l_stripped.startswith("const"):
                    i += 1
                    while i < len(lines):
                        cl = lines[i]
                        cl_stripped = cl.strip()
                        if cl_stripped == ")":
                            break
                        if cl_stripped and not cl_stripped.startswith("//"):
                            const_match = re.match(
                                r'(\w+)\s+(?:\w+\s+)?=\s*"([^"]*)"', cl_stripped
                            )
                            if const_match:
                                const_values.append(const_match.group(2))
                        i += 1
                    break
                elif l_stripped.startswith("var"):
                    i += 1
                    while i < len(lines):
                        if lines[i].strip() == ")":
                            break
                        i += 1
                    break
                else:
                    i += 1

            if type_def:
                enum_def = {
                    "name": enum_name,
                    "type_def": type_def,
                    "values": const_values,
                    "description": "",
                }

                for cl in comment_lines:
                    cl_s = cl.strip()
                    if cl_s:
                        enum_def["description"] = cl_s
                        break

                enums.append(enum_def)
        else:
            i += 1

    return enums


def parse_model_fields_from_struct(struct_line, content):
    """Parse fields from a Go struct definition line and subsequent lines."""
    fields = []

    match = re.match(r"type\s+(\w+)\s+struct\s*\{", struct_line)
    if not match:
        return fields, ""

    struct_name = match.group(1)

    lines = content.split("\n")
    struct_started = False
    brace_depth = 0
    struct_content = []

    struct_pattern = re.compile(r'^type\s+' + re.escape(struct_name) + r'\s+struct\s*\{')

    for line in lines:
        stripped = line.strip()
        if not struct_started and struct_pattern.match(stripped):
            struct_started = True
            brace_depth = stripped.count("{") - stripped.count("}")
            continue
        if struct_started:
            brace_depth += stripped.count("{") - stripped.count("}")
            if brace_depth <= 0:
                break
            if stripped and not stripped.startswith("//"):
                struct_content.append(stripped)

    for sc in struct_content:
        field_match = re.match(
            r'(\w+)\s+(\S+)\s+`json:"([^"]*)"`', sc
        )
        if field_match:
            fname = field_match.group(1)
            ftype = field_match.group(2)
            jtag = field_match.group(3)
            jname = jtag.split(",")[0]

            fdesc = ""
            fields.append(
                {
                    "name": fname,
                    "type": ftype,
                    "json_name": jname,
                    "description": fdesc,
                }
            )
        else:
            field_match_no_tag = re.match(
                r'(\w+)\s+(\S+)\s*$', sc
            )
            if field_match_no_tag:
                fname = field_match_no_tag.group(1)
                ftype = field_match_no_tag.group(2)
                if ftype.startswith("`") or fname in ("type", "struct", "//"):
                    continue
                jname = re.sub(r'([A-Z])', r'_\1', fname).lower().lstrip('_')
                fields.append(
                    {
                        "name": fname,
                        "type": ftype,
                        "json_name": jname,
                        "description": "",
                    }
                )

    return fields, struct_name


def build_definition_from_model(model_def, all_structs_content):
    """Build a Swagger definition from a model definition."""
    name = model_def["name"]
    struct_line = model_def["struct_line"]
    description = model_def["description"]
    struct_name = model_def.get("struct_name", "")

    if not struct_name:
        match = re.match(r"type\s+(\w+)\s+struct", struct_line)
        if match:
            struct_name = match.group(1)

    fields = []

    for content in all_structs_content:
        if struct_name in content:
            flds, _ = parse_model_fields_from_struct(struct_line, content)
            if flds:
                fields = flds
                break

    properties = OrderedDict()
    for f in fields:
        go_type = f["type"]
        json_name = f.get("json_name", f["name"])
        type_info = parse_go_type_for_definition(go_type, f["name"])
        prop = type_info
        prop["x-go-name"] = f["name"]

        if f.get("description"):
            prop["description"] = f["description"]

        properties[json_name] = prop

    definition = OrderedDict()
    if description:
        definition["description"] = description
    definition["type"] = "object"
    definition["properties"] = properties
    definition["x-go-package"] = "gitea.dev/modules/structs"

    return {name: definition}


def parse_go_type_for_definition(go_type, field_name=""):
    """Parse a Go type for definition generation, returning a Swagger property dict."""
    go_type = go_type.strip()

    if go_type in ("any", "interface{}", "interface {}"):
        return {}

    if go_type == "struct{}" or go_type == "struct {}":
        return {"type": "object"}

    if go_type in GO_TYPE_MAP:
        result = dict(GO_TYPE_MAP[go_type])
        return result

    if go_type.startswith("[]"):
        inner = go_type[2:].strip()
        items = parse_go_type_for_definition(inner)
        return {"type": "array", "items": items}

    if go_type.startswith("*"):
        inner = go_type[1:].strip()
        return parse_go_type_for_definition(inner)

    if go_type.startswith("map["):
        return {"type": "object"}

    ref_name = go_type.split(".")[-1] if "." in go_type else go_type
    return {"$ref": "#/definitions/" + ref_name}


def build_response_definition(resp_def, all_content):
    """Build a Swagger response definition from a parsed response annotation."""
    name = resp_def["name"]
    body_type = resp_def.get("body_type")
    header_fields = resp_def.get("header_fields", [])
    description = resp_def.get("description", "")

    if body_type is None:
        body_type = "string"

    schema = build_schema_from_body_type(body_type)

    response = OrderedDict()
    response["description"] = description if description else name

    if header_fields:
        headers = OrderedDict()
        for hf in header_fields:
            h_name = hf.get("json_name", hf.get("name", ""))
            h_type = hf.get("type", "string")
            h_schema = parse_go_type_for_definition(h_type)
            headers[h_name] = h_schema
        response["headers"] = headers

    response["schema"] = schema

    return {name: response}


def build_schema_from_body_type(body_type):
    """Build a Swagger schema from a Go body type string."""
    body_type = body_type.strip()

    if body_type in ("any", "interface{}", "interface {}"):
        return {}

    if body_type == "struct{}" or body_type == "struct {}":
        return {"type": "object"}

    if body_type.startswith("[]"):
        inner = body_type[2:].strip()
        items = build_schema_from_body_type(inner)
        return {"type": "array", "items": items}

    if body_type.startswith("*"):
        inner = body_type[1:].strip()
        return build_schema_from_body_type(inner)

    if body_type.startswith("map["):
        return {"type": "object"}

    if body_type in GO_TYPE_MAP:
        return dict(GO_TYPE_MAP[body_type])

    ref_name = body_type.split(".")[-1] if "." in body_type else body_type
    return {"$ref": "#/definitions/" + ref_name}


def build_path_item(operation):
    """Build a Swagger path item from an operation definition."""
    yaml = operation["yaml"]
    method = operation["method"].lower()

    path_item = OrderedDict()

    if operation.get("tag"):
        path_item["tags"] = [operation["tag"]]

    if operation.get("operation_id"):
        path_item["operationId"] = operation["operation_id"]

    if "summary" in yaml:
        path_item["summary"] = yaml["summary"]

    if "description" in yaml:
        path_item["description"] = yaml["description"]

    if "produces" in yaml:
        path_item["produces"] = yaml["produces"]

    if "consumes" in yaml:
        path_item["consumes"] = yaml["consumes"]

    if "parameters" in yaml and yaml["parameters"]:
        path_item["parameters"] = yaml["parameters"]

    if "responses" in yaml and yaml["responses"]:
        path_item["responses"] = yaml["responses"]

    if "security" in yaml:
        path_item["security"] = yaml["security"]

    return {method: path_item}


def build_enum_definition(enum_def):
    """Build a Swagger enum definition from an enum annotation."""
    name = enum_def["name"]
    values = enum_def["values"]
    description = enum_def.get("description", "")

    definition = OrderedDict()
    if description:
        definition["description"] = description
    definition["type"] = "string"
    if values:
        definition["enum"] = values

    return {name: definition}


def collect_all_go_files():
    """Collect all Go files from the scan directories."""
    all_files = []
    for d in SCAN_DIRS:
        if os.path.isdir(d):
            all_files.extend(find_go_files(d))
        else:
            log.warning("Directory not found: %s", d)
    return all_files


def collect_struct_definitions():
    """Collect all struct definitions from modules/ and models/ directories."""
    structs_content = []
    for dir_path in [
        os.path.join(PROJECT_ROOT, "modules"),
        os.path.join(PROJECT_ROOT, "models"),
    ]:
        if os.path.isdir(dir_path):
            for f in find_go_files(dir_path):
                content = read_file(f)
                if content:
                    structs_content.append(content)
    return structs_content


def parse_all_go_structs(content, filepath=""):
    """Parse all struct definitions from Go file content.

    Finds all 'type X struct { ... }' patterns and extracts field
    information including comments as descriptions, json tags,
    enum annotations, required annotations, etc.
    """
    structs = []
    lines = content.split("\n")
    i = 0

    while i < len(lines):
        stripped = lines[i].strip()

        match = re.match(r"type\s+(\w+)\s+struct\s*\{", stripped)
        if match:
            struct_name = match.group(1)
            start_line = i

            pre_comment_lines = []
            j = start_line - 1
            while j >= 0:
                prev = lines[j]
                prev_stripped = prev.strip()
                if prev_stripped.startswith("//"):
                    pre_comment_lines.insert(0, strip_comment_prefix(prev))
                    j -= 1
                elif prev_stripped == "":
                    j -= 1
                else:
                    break

            struct_description = ""
            for cl in pre_comment_lines:
                cl_s = cl.strip()
                if cl_s and not cl_s.startswith("swagger:"):
                    struct_description = cl_s
                    break

            i += 1
            brace_depth = stripped.count("{") - stripped.count("}")
            struct_body_lines = []

            while i < len(lines) and brace_depth > 0:
                l = lines[i]
                l_stripped = l.strip()
                brace_depth += l_stripped.count("{") - l_stripped.count("}")
                if brace_depth > 0 or (brace_depth == 0 and l_stripped == "}"):
                    struct_body_lines.append(l)
                i += 1

            fields = parse_struct_body_fields(struct_body_lines, content, start_line)

            struct_def = {
                "name": struct_name,
                "description": struct_description,
                "fields": fields,
                "filepath": filepath,
            }
            structs.append(struct_def)
        else:
            i += 1

    return structs


def parse_struct_body_fields(body_lines, full_content, struct_start_line):
    """Parse fields from a struct's body lines.

    Handles:
    - Comment lines as field descriptions
    - json tags (name, omitempty, etc.)
    - json:"-" to skip fields
    - enum: annotations for inline enums
    - required: annotations
    - swagger:strfmt date-time for time fields
    - Nested/anonymous structs
    """
    fields = []
    pending_comments = []
    lines = body_lines
    i = 0

    while i < len(lines):
        line = lines[i]
        stripped = line.strip()

        if not stripped:
            i += 1
            continue

        if stripped.startswith("//"):
            comment_text = strip_comment_prefix(line).strip()
            if comment_text:
                if not comment_text.startswith("swagger:") or comment_text.startswith("swagger:strfmt"):
                    pending_comments.append(comment_text)
            i += 1
            continue

        if stripped == "}":
            i += 1
            continue

        field = try_parse_field_line(stripped, pending_comments, full_content, struct_start_line)
        if field:
            if field.get("skip"):
                pass
            else:
                fields.append(field)
            pending_comments = []
            i += 1
            continue

        if stripped.startswith("`") or (stripped.endswith("`") and "`" in stripped):
            tag_match = re.search(r'`([^`]*)`', stripped)
            if tag_match and pending_comments:
                pass
            i += 1
            continue

        if "//" in stripped:
            code_part, _, _ = stripped.partition("//")
            field = try_parse_field_line(code_part.strip(), pending_comments, full_content, struct_start_line)
            if field:
                if not field.get("skip"):
                    fields.append(field)
                pending_comments = []
                i += 1
                continue

        i += 1

    return fields


def try_parse_field_line(line, pending_comments, full_content, struct_start_line):
    """Try to parse a single struct field line."""
    field = {}

    if not line or line == "}" or line.startswith("//"):
        return None

    tag_match = re.search(r'`([^`]*)`', line)
    if tag_match:
        before_tag = line[:tag_match.start()].strip()
        tag_content = tag_match.group(1)

        field_match = re.match(r'(\w+)\s+(.+)', before_tag)
        if not field_match:
            return None

        fname = field_match.group(1)
        ftype = field_match.group(2).strip()

        json_tag = ""
        json_name = ""
        is_swagger_ignore = False
        swaggertype = None

        for tag_part in tag_content.split(" "):
            tag_part = tag_part.strip()
            if tag_part.startswith("json:"):
                json_tag = tag_part[5:].strip('"')
                json_name = json_tag.split(",")[0]
                if json_name == "-":
                    is_swagger_ignore = True
            elif tag_part.startswith("swaggertype:"):
                swaggertype = tag_part[len("swaggertype:"):].strip('"')
            elif tag_part.startswith("swaggerignore"):
                is_swagger_ignore = True

        if is_swagger_ignore or json_name == "-":
            return {"skip": True, "name": fname}

        if json_name and json_name != "-":
            jname = json_name
        else:
            jname = re.sub(r'([A-Z])', r'_\1', fname).lower().lstrip('_')

        description = ""
        enum_values = None
        is_required = False

        for cl in pending_comments:
            cl_stripped = cl.strip()
            if cl_stripped.startswith("swagger:strfmt"):
                continue
            if cl_stripped.startswith("enum:") or cl_stripped.startswith("enum :"):
                enum_match = re.search(r'enum:\s*\[([^\]]*)\]', cl_stripped)
                if enum_match:
                    vals_str = enum_match.group(1)
                    enum_values = [v.strip().strip('"') for v in vals_str.split(",")]
            elif cl_stripped.startswith("required:") or cl_stripped.startswith("required :"):
                required_match = re.search(r'required:\s*(true|false)', cl_stripped, re.IGNORECASE)
                if required_match and required_match.group(1).lower() == "true":
                    is_required = True
            elif cl_stripped:
                if not description:
                    description = cl_stripped

        field = {
            "name": fname,
            "type": ftype,
            "json_name": jname,
            "description": description,
            "enum": enum_values,
            "required": is_required,
            "swaggertype": swaggertype,
        }
        return field
    else:
        field_match = re.match(r'(\w+)\s+(\S+)\s*$', line)
        if field_match:
            fname = field_match.group(1)
            ftype = field_match.group(2)
            if ftype.startswith("`") or fname in ("type", "struct"):
                return None

            jname = re.sub(r'([A-Z])', r'_\1', fname).lower().lstrip('_')

            description = ""
            enum_values = None
            is_required = False

            for cl in pending_comments:
                cl_stripped = cl.strip()
                if cl_stripped.startswith("swagger:strfmt"):
                    continue
                if cl_stripped.startswith("enum:") or cl_stripped.startswith("enum :"):
                    enum_match = re.search(r'enum:\s*\[([^\]]*)\]', cl_stripped)
                    if enum_match:
                        vals_str = enum_match.group(1)
                        enum_values = [v.strip().strip('"') for v in vals_str.split(",")]
                elif cl_stripped.startswith("required:") or cl_stripped.startswith("required :"):
                    required_match = re.search(r'required:\s*(true|false)', cl_stripped, re.IGNORECASE)
                    if required_match and required_match.group(1).lower() == "true":
                        is_required = True
                elif cl_stripped:
                    if not description:
                        description = cl_stripped

            return {
                "name": fname,
                "type": ftype,
                "json_name": jname,
                "description": description,
                "enum": enum_values,
                "required": is_required,
                "swaggertype": None,
            }

    return None


def build_definition_from_struct(struct_def):
    """Build a Swagger 2.0 definition from a parsed struct definition."""
    name = struct_def["name"]
    description = struct_def.get("description", "")
    fields = struct_def.get("fields", [])

    properties = OrderedDict()
    required_fields = []

    for f in fields:
        go_type = f["type"]
        json_name = f.get("json_name", f["name"])
        swaggertype = f.get("swaggertype")

        if swaggertype:
            type_info = parse_swaggertype(swaggertype)
        else:
            type_info = parse_go_type_for_definition(go_type, f["name"])

        prop = type_info
        prop["x-go-name"] = f["name"]

        if f.get("description"):
            prop["description"] = f["description"]

        if f.get("enum"):
            prop["enum"] = f["enum"]

        if f.get("required"):
            required_fields.append(json_name)

        properties[json_name] = prop

    definition = OrderedDict()
    if description:
        definition["description"] = description
    definition["type"] = "object"
    definition["properties"] = properties
    definition["x-go-package"] = "gitea.dev/modules/structs"

    if required_fields:
        definition["required"] = required_fields

    return {name: definition}


def parse_swaggertype(swaggertype_str):
    """Parse a swaggertype tag value into a Swagger type dict."""
    swaggertype_str = swaggertype_str.strip()
    if swaggertype_str in ("any", "interface{}", "interface {}"):
        return {}

    if swaggertype_str == "struct{}" or swaggertype_str == "struct {}":
        return {"type": "object"}

    if swaggertype_str in GO_TYPE_MAP:
        return dict(GO_TYPE_MAP[swaggertype_str])

    if swaggertype_str.startswith("[]"):
        inner = swaggertype_str[2:].strip()
        items = parse_swaggertype(inner)
        return {"type": "array", "items": items}

    if swaggertype_str.startswith("*"):
        inner = swaggertype_str[1:].strip()
        return parse_swaggertype(inner)

    if swaggertype_str.startswith("map["):
        return {"type": "object"}

    return {"$ref": "#/definitions/" + swaggertype_str}


def main():
    log.info("Starting swagger parsing...")

    if not os.path.exists(BASE_INPUT):
        log.error("Base input file not found: %s", BASE_INPUT)
        sys.exit(1)

    with open(BASE_INPUT, "r", encoding="utf-8") as f:
        try:
            spec = json.load(f, object_pairs_hook=OrderedDict)
        except json.JSONDecodeError as e:
            log.error("Invalid JSON in base input: %s", e)
            sys.exit(1)

    log.info("Base input loaded from %s", BASE_INPUT)

    spec.setdefault("paths", OrderedDict())
    spec.setdefault("definitions", OrderedDict())
    spec.setdefault("responses", OrderedDict())

    all_files = collect_all_go_files()
    log.info("Found %d Go files to scan", len(all_files))

    all_content_cache = {}
    for f in all_files:
        content = read_file(f)
        if content:
            all_content_cache[f] = content

    structs_content = collect_struct_definitions()

    all_parsed_structs = []
    for scontent in structs_content:
        parsed = parse_all_go_structs(scontent)
        all_parsed_structs.extend(parsed)

    meta_found = None
    all_operations = []
    all_responses = []
    all_models = []
    all_enums = []

    for filepath, content in all_content_cache.items():
        meta = parse_meta(content)
        if meta and not meta_found:
            meta_found = meta
            log.info("Found swagger:meta in %s", filepath)

        operations = parse_operations(content, filepath)
        if operations:
            all_operations.extend(operations)

        responses = parse_responses(content, filepath)
        if responses:
            all_responses.extend(responses)

        models = parse_models(content)
        if models:
            all_models.extend(models)

        enums = parse_enums(content)
        if enums:
            all_enums.extend(enums)

    if meta_found:
        for key, val in meta_found.items():
            if key == "license":
                if "info" not in spec:
                    spec["info"] = OrderedDict()
                spec["info"]["license"] = val
            elif key not in spec:
                spec[key] = val
            else:
                if isinstance(spec[key], list) and isinstance(val, list):
                    spec[key].extend(val)

    log.info("Found %d operations", len(all_operations))
    log.info("Found %d responses", len(all_responses))
    log.info("Found %d models", len(all_models))
    log.info("Found %d enums", len(all_enums))
    log.info("Found %d parsed structs", len(all_parsed_structs))

    for op in all_operations:
        path = op["path"]
        method_path = build_path_item(op)
        if path not in spec["paths"]:
            spec["paths"][path] = OrderedDict()
        spec["paths"][path].update(method_path)

    for resp_def in all_responses:
        resp_name = resp_def["name"]
        if resp_name not in spec["responses"]:
            resp = build_response_definition(resp_def, structs_content)
            spec["responses"].update(resp)

    for model_def in all_models:
        model_name = model_def["name"]
        if model_name and model_name not in spec["definitions"]:
            defn = build_definition_from_model(model_def, structs_content)
            if defn:
                spec["definitions"].update(defn)

    for enum_def in all_enums:
        enum_name = enum_def["name"]
        if enum_name not in spec["definitions"]:
            defn = build_enum_definition(enum_def)
            if defn:
                spec["definitions"].update(defn)

    for struct_def in all_parsed_structs:
        struct_name = struct_def["name"]
        if struct_name and struct_name not in spec["definitions"]:
            defn = build_definition_from_struct(struct_def)
            if defn:
                spec["definitions"].update(defn)

    ensure_required_fields(spec)
    fix_broken_refs(spec)

    output_dir = os.path.dirname(OUTPUT_FILE)
    os.makedirs(output_dir, exist_ok=True)

    with open(OUTPUT_FILE, "w", encoding="utf-8") as f:
        json.dump(spec, f, indent=2, ensure_ascii=False)
        f.write("\n")

    log.info("Swagger spec generated: %s", OUTPUT_FILE)
    log.info("Paths: %d", len(spec.get("paths", {})))
    log.info("Definitions: %d", len(spec.get("definitions", {})))
    log.info("Responses: %d", len(spec.get("responses", {})))


def ensure_required_fields(spec):
    """Ensure required Swagger 2.0 fields are present."""
    if "swagger" not in spec:
        spec["swagger"] = "2.0"

    if "info" not in spec:
        spec["info"] = OrderedDict()
        spec["info"]["title"] = "Gitea API"
        spec["info"]["version"] = "{{.SwaggerAppVer}}"

    if "paths" not in spec:
        spec["paths"] = OrderedDict()

    if "definitions" not in spec:
        spec["definitions"] = OrderedDict()

    if "responses" not in spec:
        spec["responses"] = OrderedDict()


def fix_broken_refs(spec):
    """Replace $ref references to non-existent definitions with empty schema."""
    existing_defs = set(spec.get("definitions", {}).keys())
    existing_responses = set(spec.get("responses", {}).keys())

    def _fix(obj, kind="definitions"):
        if isinstance(obj, dict):
            if "$ref" in obj:
                ref = obj["$ref"]
                if kind == "responses" and ref.startswith("#/responses/"):
                    ref_name = ref[len("#/responses/"):]
                    if ref_name not in existing_responses:
                        obj.pop("$ref", None)
                        obj["description"] = "Removed broken reference: " + ref_name
                elif ref.startswith("#/definitions/"):
                    ref_name = ref[len("#/definitions/"):]
                    if ref_name not in existing_defs:
                        obj.clear()
            else:
                for v in obj.values():
                    _fix(v, kind)
        elif isinstance(obj, list):
            for item in obj:
                _fix(item, kind)

    for path_item in spec.get("paths", {}).values():
        if isinstance(path_item, dict):
            for op in path_item.values():
                if isinstance(op, dict):
                    for key in ("parameters", "responses"):
                        if key in op:
                            _fix(op[key], kind="responses" if key == "responses" else "definitions")
                    _fix(op, kind="definitions")

    for defn in spec.get("definitions", {}).values():
        _fix(defn, kind="definitions")

    for resp in spec.get("responses", {}).values():
        if isinstance(resp, dict):
            for key in ("schema", "headers"):
                if key in resp:
                    _fix(resp[key], kind="definitions")
            if "headers" in resp:
                for h in resp["headers"].values():
                    _fix(h, kind="definitions")


if __name__ == "__main__":
    main()