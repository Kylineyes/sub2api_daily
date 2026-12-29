// 看板前端共享常量：统一换算、导出与图表尺寸，避免魔法数字。
var TOKENS_PER_M = 1000000; // 1M = 1,000,000 token
var HOURS_PER_DAY = 24;
var CHART_MODEL_COLUMNS = 3;
var CHART_Y_TICK_FONT = 10;
var CHART_POINT_RADIUS = 3;
var EXPORT_WIDTH = 1400;
var EXPORT_WINDOW_WIDTH = 1440;
var EXPORT_SCALE = 2;
var EXPORT_BG = "#f4f6f9";
var SLOTS_PER_DAY = 144; // 一天 10 分钟槽数
var SLOT_MINUTES = 10;
// 图表统一样式常量：颜色、线宽、张力、刻度上限与稀疏点阈值，避免样式魔法数字散落。
var CHART_COLOR_GREEN = "#128a4f";
var CHART_COLOR_ORANGE = "#b45309";
var CHART_COLOR_INDIGO = "#4f46e5";
var CHART_BORDER_WIDTH = 2;
var CHART_LINE_TENSION = 0.25;
var CHART_MAX_TICKS_LONG = 10;
var CHART_MAX_TICKS_SHORT = 6;
var CHART_LEGEND_BOX_WIDTH = 10;
var CHART_SPARSE_POINT_THRESHOLD = 2; // 数据点不超过该值时显示数据点，避免单点不可见
