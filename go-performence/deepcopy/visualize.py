#!/usr/bin/env python3
"""
Benchmark Results Visualizer
Parses BENCHMARK_REPORT.md and creates a simple text-based comparison chart
"""

import re
import sys
from pathlib import Path


def parse_table(content, section_name):
    """Extract benchmark data from a specific section"""
    pattern = rf"### {section_name}.*?\n\n\| Method.*?\n\|.*?\n(.*?)\n\n"
    match = re.search(pattern, content, re.DOTALL)
    
    if not match:
        return None
    
    table_rows = match.group(1).strip().split('\n')
    results = {}
    
    for row in table_rows:
        parts = [p.strip() for p in row.split('|') if p.strip()]
        if len(parts) >= 4:
            method = parts[0].replace('DeepCopy', '')
            time = float(parts[1].replace('ns/op', '').strip())
            memory = int(parts[2].replace('B/op', '').strip())
            allocs = int(parts[3].strip())
            results[method] = {'time': time, 'memory': memory, 'allocs': allocs}
    
    return results


def create_bar_chart(label, values, max_width=50):
    """Create a simple text-based bar chart"""
    max_val = max(values.values())
    
    print(f"\n{label}:")
    print("=" * 60)
    
    for name, value in sorted(values.items(), key=lambda x: x[1]):
        bar_width = int((value / max_val) * max_width)
        bar = '█' * bar_width
        print(f"{name:12} {bar} {value:.1f}")


def main():
    report_path = Path(__file__).parent / 'BENCHMARK_REPORT.md'
    
    if not report_path.exists():
        print("Error: BENCHMARK_REPORT.md not found!")
        print("Run ./run_benchmark.sh first to generate the report.")
        sys.exit(1)
    
    content = report_path.read_text()
    
    # Extract system info
    cpu_match = re.search(r'CPU: (.+)', content)
    os_match = re.search(r'OS: (\w+)', content)
    arch_match = re.search(r'Architecture: (\w+)', content)
    
    print("\n" + "=" * 60)
    print("  DEEPCOPY BENCHMARK VISUALIZATION")
    print("=" * 60)
    if cpu_match:
        print(f"CPU: {cpu_match.group(1)}")
    if os_match and arch_match:
        print(f"OS: {os_match.group(1)} ({arch_match.group(1)})")
    print("=" * 60)
    
    # Parse all sections
    sections = [
        (r'Simple Struct \(String, Int, Email\)', 'Simple Struct'),
        (r'Complex Struct \(Nested, Slices, Maps, Pointers\)', 'Complex Struct'),
        (r'Slice of Structs \(5 elements\)', 'Slice (5 items)'),
        (r'Map \(Mixed types, Nested\)', 'Map (Mixed)')
    ]
    
    for pattern, display_name in sections:
        data = parse_table(content, pattern)
        if data:
            print(f"\n\n{'─' * 60}")
            print(f"  {display_name.upper()}")
            print('─' * 60)
            
            # Time comparison
            times = {k: v['time'] for k, v in data.items()}
            create_bar_chart("⏱️  Time (ns/op) - Lower is Better", times)
            
            # Memory comparison
            memory = {k: v['memory'] for k, v in data.items()}
            create_bar_chart("💾 Memory (B/op) - Lower is Better", memory)
            
            # Allocations comparison
            allocs = {k: v['allocs'] for k, v in data.items()}
            create_bar_chart("📦 Allocations - Lower is Better", allocs)
            
            # Winner summary
            best_time = min(times, key=times.get)
            best_memory = min(memory, key=memory.get)
            best_allocs = min(allocs, key=allocs.get)
            
            print(f"\n🏆 Winners:")
            print(f"   Speed:    {best_time}")
            print(f"   Memory:   {best_memory}")
            print(f"   Allocs:   {best_allocs}")
    
    print("\n\n" + "=" * 60)
    print("  RECOMMENDATIONS")
    print("=" * 60)
    print("\n✅ Use Mohae for simple, flat structures")
    print("✅ Use Copier for complex, nested data")
    print("❌ Avoid Native (JSON) for performance-critical code")
    print("\nFor detailed analysis, see: BENCHMARK_REPORT.md")
    print("=" * 60 + "\n")


if __name__ == '__main__':
    main()
