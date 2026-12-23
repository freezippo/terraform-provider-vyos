"""Change cache.py of VyOS to JSON. Run: python3 -I cache2json.py cache.py > tree.json

The script reads the file as text. It does not import or run it.
"""
import ast
import json
import sys

text = open(sys.argv[1]).read().split("=", 1)[1]
tree = ast.literal_eval(text.strip())
tree.pop("component_version", None)
json.dump(tree, sys.stdout, indent=1, sort_keys=True)
