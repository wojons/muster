# Multi-step Workflow Script (Starlark DSL)

def transform_data(data):
    """Transform data to uppercase"""
    return data.upper()

def validate_data(data):
    """Validate data has at least 3 characters"""
    return len(data) >= 3

def workflow(data):
    """Run the workflow: validate the input, then transform and report."""
    # Starlark forbids `if` at top level, so the branching lives in a
    # function that the script calls below.
    if validate_data(data):
        output = transform_data(data)
        print("Output:", output)
        print("Success: Data validated and transformed")
    else:
        print("Error: Data validation failed")

# Workflow
input_data = "hello world"
print("Input:", input_data)
workflow(input_data)
