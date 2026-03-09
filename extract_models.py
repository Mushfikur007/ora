#!/usr/bin/env python3
"""Extract all Odoo model definitions and fields from specified modules."""

import os
import re
import ast
import sys

BASE_DIR = "/home/betopia/ora/ora/modules_to_create_in_ora"

MODULES = [
    "account", "sale", "sale_management", "purchase", "stock", "mrp",
    "hr", "hr_payroll", "hr_expense", "hr_recruitment", "hr_attendance",
    "hr_holidays", "project", "crm", "fleet", "maintenance",
    "quality", "quality_control", "helpdesk", "website", "website_sale",
    "point_of_sale", "pos_restaurant", "mail", "calendar", "contacts",
    "event", "survey", "documents", "sign", "planning", "hr_timesheet",
    "lunch", "repair",
]

FIELD_TYPES = [
    'Char', 'Integer', 'Float', 'Boolean', 'Date', 'Datetime', 'Text',
    'Selection', 'Binary', 'Html', 'Monetary', 'One2many', 'Many2one',
    'Many2many', 'Image', 'Reference', 'Json', 'Properties',
    'PropertiesDefinition', 'Id',
]

# Regex to match field assignments like: field_name = fields.Char(...)
# We handle multi-line by reading whole file
FIELD_PATTERN = re.compile(
    r'^\s{4}(\w+)\s*=\s*fields\.(' + '|'.join(FIELD_TYPES) + r')\s*\(',
    re.MULTILINE
)

# Match class definitions with _name
CLASS_PATTERN = re.compile(
    r'^class\s+(\w+)\s*\((.*?)\)\s*:', re.MULTILINE
)

NAME_PATTERN = re.compile(
    r'''^\s{4}_name\s*=\s*['\"]([^'\"]+)['\"]''', re.MULTILINE
)

INHERIT_PATTERN = re.compile(
    r'''^\s{4}_inherit\s*=\s*['\"]([^'\"]+)['\"]''', re.MULTILINE
)

INHERIT_LIST_PATTERN = re.compile(
    r'''^\s{4}_inherit\s*=\s*\[([^\]]+)\]''', re.MULTILINE
)


def get_manifest_name(module_path):
    """Read module name from __manifest__.py"""
    manifest_path = os.path.join(module_path, '__manifest__.py')
    if not os.path.exists(manifest_path):
        return None
    try:
        with open(manifest_path, 'r') as f:
            content = f.read()
        # Parse the manifest dict
        tree = ast.parse(content, mode='eval')
        if isinstance(tree.body, ast.Dict):
            for key, value in zip(tree.body.keys, tree.body.values):
                if isinstance(key, ast.Constant) and key.value == 'name':
                    if isinstance(value, ast.Constant):
                        return value.value
    except Exception:
        # Fallback: regex
        m = re.search(r"['\"]name['\"]\s*:\s*['\"]([^'\"]+)['\"]", content)
        if m:
            return m.group(1)
    return None


def extract_field_params(line, full_content, line_start_pos):
    """Extract the full parameter string for a field, handling multi-line."""
    # Find the opening paren position after fields.Type
    match = re.search(r'fields\.(?:' + '|'.join(FIELD_TYPES) + r')\s*\(', line)
    if not match:
        return ""
    
    # Find the position in full content
    paren_start = full_content.find(line.strip(), line_start_pos)
    if paren_start == -1:
        return line[match.end():].rstrip().rstrip(')')
    
    start = paren_start + match.start() + len(match.group())
    depth = 1
    i = start
    while i < len(full_content) and depth > 0:
        ch = full_content[i]
        if ch == '(':
            depth += 1
        elif ch == ')':
            depth -= 1
        elif ch in ('"', "'"):
            # Skip string
            if full_content[i:i+3] in ('"""', "'''"):
                end_quote = full_content[i:i+3]
                i += 3
                while i < len(full_content) - 2:
                    if full_content[i:i+3] == end_quote:
                        i += 2
                        break
                    i += 1
            else:
                quote = ch
                i += 1
                while i < len(full_content):
                    if full_content[i] == '\\':
                        i += 1
                    elif full_content[i] == quote:
                        break
                    i += 1
        i += 1
    
    params = full_content[start:i-1].strip()
    # Clean up multi-line params
    params = re.sub(r'\s+', ' ', params)
    # Truncate very long params
    if len(params) > 200:
        params = params[:200] + '...'
    return params


def extract_models_from_file(filepath):
    """Extract all model definitions and fields from a Python file."""
    try:
        with open(filepath, 'r') as f:
            content = f.read()
    except Exception:
        return []

    models = []
    
    # Find all class definitions
    class_matches = list(CLASS_PATTERN.finditer(content))
    
    for idx, class_match in enumerate(class_matches):
        class_name = class_match.group(1)
        class_bases = class_match.group(2)
        
        # Only process Odoo model classes
        if not any(base.strip() in ('models.Model', 'models.TransientModel', 'models.AbstractModel')
                   for base in class_bases.split(',')):
            continue
        
        # Determine class body boundaries
        class_start = class_match.end()
        if idx + 1 < len(class_matches):
            class_end = class_matches[idx + 1].start()
        else:
            class_end = len(content)
        
        class_body = content[class_start:class_end]
        
        # Get _name
        name_match = NAME_PATTERN.search(class_body)
        model_name = name_match.group(1) if name_match else None
        
        # Get _inherit
        inherit_match = INHERIT_PATTERN.search(class_body)
        inherit_list_match = INHERIT_LIST_PATTERN.search(class_body)
        
        inherits = []
        if inherit_list_match:
            inherit_str = inherit_list_match.group(1)
            inherits = re.findall(r"['\"]([^'\"]+)['\"]", inherit_str)
        elif inherit_match:
            inherits = [inherit_match.group(1)]
        
        if not model_name and inherits:
            model_name = inherits[0] if len(inherits) == 1 else None
        
        # Determine model type
        model_type = 'Model'
        if 'TransientModel' in class_bases:
            model_type = 'TransientModel'
        elif 'AbstractModel' in class_bases:
            model_type = 'AbstractModel'
        
        # Extract fields
        fields_list = []
        for field_match in FIELD_PATTERN.finditer(class_body):
            field_name = field_match.group(1)
            field_type = field_match.group(2)
            
            # Get the line containing this field
            line_start = class_body.rfind('\n', 0, field_match.start()) + 1
            line_end = class_body.find('\n', field_match.end())
            if line_end == -1:
                line_end = len(class_body)
            line = class_body[line_start:line_end]
            
            # Extract key params
            params = extract_field_params(line, class_body, field_match.start())
            
            fields_list.append({
                'name': field_name,
                'type': field_type,
                'params': params,
            })
        
        if model_name or fields_list:
            models.append({
                'class_name': class_name,
                'model_name': model_name,
                'model_type': model_type,
                'inherits': inherits,
                'fields': fields_list,
                'file': filepath,
            })
    
    return models


def process_module(module_name):
    """Process a single module and return its models."""
    module_path = os.path.join(BASE_DIR, module_name)
    
    if not os.path.isdir(module_path):
        return None
    
    manifest_name = get_manifest_name(module_path)
    models_dir = os.path.join(module_path, 'models')
    
    if not os.path.isdir(models_dir):
        return {
            'module': module_name,
            'manifest_name': manifest_name,
            'models': [],
        }
    
    all_models = []
    
    # Walk the models directory
    for root, dirs, files in os.walk(models_dir):
        for filename in sorted(files):
            if filename.endswith('.py') and filename != '__init__.py':
                filepath = os.path.join(root, filename)
                models = extract_models_from_file(filepath)
                all_models.extend(models)
    
    return {
        'module': module_name,
        'manifest_name': manifest_name,
        'models': all_models,
    }


def format_report(results):
    """Format the extraction results as markdown."""
    output = []
    output.append("# Odoo Module Models & Fields Report\n")
    
    total_models = 0
    total_fields = 0
    
    for result in results:
        if result is None:
            continue
        
        module = result['module']
        manifest = result['manifest_name'] or 'Unknown'
        models = result['models']
        
        output.append(f"\n## {manifest} (`{module}/`)")
        output.append(f"")
        
        if not models:
            output.append("*No models found in models/ directory*\n")
            continue
        
        for model in models:
            total_models += 1
            model_name = model['model_name'] or '(inherits: ' + ', '.join(model['inherits']) + ')'
            class_name = model['class_name']
            model_type = model['model_type']
            
            inherit_info = ""
            if model['inherits'] and model['model_name']:
                if model['inherits'] != [model['model_name']]:
                    inherit_info = f" [inherits: {', '.join(model['inherits'])}]"
            
            output.append(f"### Model: `{model_name}` ({class_name}) [{model_type}]{inherit_info}")
            output.append(f"*File: {os.path.relpath(model['file'], BASE_DIR)}*\n")
            
            if model['fields']:
                for field in model['fields']:
                    total_fields += 1
                    params = field['params']
                    if params:
                        output.append(f"- `{field['name']}`: **{field['type']}**({params})")
                    else:
                        output.append(f"- `{field['name']}`: **{field['type']}**()")
            else:
                output.append("*No new fields defined (extends existing model)*")
            
            output.append("")
    
    # Add summary at beginning
    summary = f"\n**Summary: {total_models} models, {total_fields} fields across {len([r for r in results if r])} modules**\n"
    output.insert(1, summary)
    
    return '\n'.join(output)


if __name__ == '__main__':
    results = []
    for module in MODULES:
        print(f"Processing {module}...", file=sys.stderr)
        result = process_module(module)
        results.append(result)
    
    report = format_report(results)
    print(report)
