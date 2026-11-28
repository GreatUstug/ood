//
// Created by maxim on 04.10.2026.
//

#ifndef L3_EDITORVIEW_H
#define L3_EDITORVIEW_H
#include "Toolbar.h"
#include "gfx/ICanvas.h"
#include "SFML/Graphics/RectangleShape.hpp"
#include "SFML/Graphics/Text.hpp"
#include "Model/Picture.h"
#include "DrawSelectionFrame.h"
#include "../Model/EditorState.h"
#include "CursorType.h"
#include "DrawVisitor.h"
#include "SFML/Graphics/RenderWindow.hpp"
#include "SFML/Window/Cursor.hpp"

class EditorView
{
public:
	EditorView(const shapes::Picture& picture,
		const EditorState& state,
		gfx::ICanvas& canvas,
		sf::RenderWindow& window, sf::Font& font, const Toolbar& toolbar)
		: m_picture(picture), m_state(state), m_canvas(canvas), m_window(window), m_font(font), m_toolbar(toolbar)
	{
	}

	void Render()
	{
		for (const auto& id : m_picture.GetOrder())
		{
			const auto& f = m_picture.GetShape(id);
			auto [startTime, endTime] = f.GetInterval();

			if (m_state.currentTime < startTime || m_state.currentTime > endTime)
			{
				continue;
			}
			auto pvIt = m_state.preview.find(id);

			if (pvIt != m_state.preview.end() && pvIt->second.bounds)
			{
				auto clone = f.Clone();
				clone->SetBounds(*pvIt->second.bounds);

				shapes::DrawVisitor v(m_canvas, f.GetFillColor(), f.GetStrokeColor(), &m_state.preview);
				clone->Accept(v);
			}
			else
			{
				shapes::DrawVisitor v(m_canvas, f.GetFillColor(), f.GetStrokeColor(), &m_state.preview);
				f.Accept(v);
			}
		}
		DrawPreview();
		const auto primary = m_state.GetSelectedIds().size() == 1 ? m_state.GetPrimarySelectedId() : "";
		for (const auto& id : m_state.GetSelectedIds())
		{
			const shapes::Figure* fig = m_picture.GetShapeDeep(id);
			if (!fig)
				continue;
			if (!m_state.IsShapeVisible(m_picture, id, m_state.currentTime))
				continue;
			shapes::Bounds drawBounds = fig->GetBounds();
			if (auto pvIt = m_state.preview.find(id); pvIt != m_state.preview.end() && pvIt->second.bounds)
			{
				drawBounds = *pvIt->second.bounds;
			}
			DrawSelectionFrame(m_canvas, drawBounds, id == primary);
		}
		RenderToolbar();
	};

	void DrawPreview()
	{
		if (m_state.mode != EditorState::Mode::Creating)
			return;
		if (!m_state.hasCreateStart)
			return;
		shapes::Bounds bounds = shapes::BoundsFromPoints(m_state.createStartX, m_state.createStartY,
			m_state.createCurrentX, m_state.createCurrentY);
		bounds = shapes::ClampToCanvas(bounds, (double)m_window.getSize().x, (double)m_window.getSize().y);

		auto figure = shapes::MakeShape(m_state.creatingType, "__preview__", bounds);
		if (!figure)
			return;
		shapes::DrawVisitor v(m_canvas, figure->GetFillColor(), figure->GetStrokeColor());
		figure->Accept(v);
		const Color previewFrame(100, 100, 255, 180);
		const Color transparent(0, 0, 0, 0);
		m_canvas.DrawRectangle(bounds.x, bounds.y, bounds.width, bounds.height,
			transparent, previewFrame);
	}

	void UpdateCursor(const sf::Vector2f& pos)
	{
		if (!m_state.HasValidSelection(m_picture))
		{
			m_window.setMouseCursor(m_cursorArrow);
			return;
		}

		const shapes::Figure* fig = m_picture.GetShapeDeep(m_state.GetPrimarySelectedId());
		if (!fig)
		{
			m_window.setMouseCursor(m_cursorArrow);
			return;
		}
		auto bounds = fig->GetBounds();
		auto h = GetActualHitTestHandle(bounds, pos.x, pos.y);
		switch (h)
		{
		case Handle::NW:
		case Handle::SE:
			m_window.setMouseCursor(m_cursorD1);
			break;

		case Handle::NE:
		case Handle::SW:
			m_window.setMouseCursor(m_cursorD2);
			break;

		case Handle::N:
		case Handle::S:
			m_window.setMouseCursor(m_cursorV);
			break;

		case Handle::E:
		case Handle::W:
			m_window.setMouseCursor(m_cursorH);
			break;

		default:
			m_window.setMouseCursor(m_cursorArrow);
			break;
		}
	}

private:
	void RenderToolbar()
	{
		for (const auto& b : m_toolbar.Buttons())
		{
			sf::RectangleShape rect({ (float)b.bounds.width, (float)b.bounds.height });
			rect.setPosition({ (float)b.bounds.x, (float)b.bounds.y });

			bool active =
				b.action == ToolbarAction::SetFillMode && m_state.colorMode == EditorState::ColorMode::Fill
				|| b.action == ToolbarAction::SetStrokeMode && m_state.colorMode == EditorState::ColorMode::Stroke;
			if (m_state.mode == EditorState::Mode::Creating)
			{
				const std::string type = m_state.creatingType;
				active = (b.action == ToolbarAction::AddRectangle && type == "rectangle")
					|| b.action == ToolbarAction::AddEllipse && type == "ellipse"
					|| b.action == ToolbarAction::AddTriangle && type == "triangle"
					|| b.action == ToolbarAction::AddLine && type == "line"
					|| b.action == ToolbarAction::AddPolygon && type == "polygon";
			}
			rect.setFillColor(active ? sf::Color(160, 200, 255) : sf::Color(220, 220, 220));
			rect.setOutlineColor(sf::Color::Black);
			rect.setOutlineThickness(1.f);
			m_window.draw(rect);

			sf::Text text(m_font);
			text.setString(b.label);
			text.setCharacterSize(14);
			text.setFillColor(sf::Color::Black);
			text.setPosition({ (float)b.bounds.x + 5, (float)b.bounds.y + 5 });
			m_window.draw(text);
		}

		auto bounds = m_toolbar.PaletteBounds();
		const auto& palette = m_toolbar.Palette();
		for (std::size_t i = 0; i < bounds.size() && i < palette.size(); ++i)
		{
			sf::RectangleShape sq({ (float)bounds[i].width, (float)bounds[i].height });
			sq.setPosition({ (float)bounds[i].x, (float)bounds[i].y });
			const auto& c = palette[i];
			sq.setFillColor(sf::Color(c.r, c.g, c.b, c.a));
			sq.setOutlineColor(sf::Color::Black);
			sq.setOutlineThickness(1.f);
			m_window.draw(sq);
		}
	}

	void SetCursor(CursorType type)
	{
		switch (type)
		{
		case CursorType::Arrow:
			m_window.setMouseCursor(m_cursorArrow);
			break;
		case CursorType::Horizontal:
			m_window.setMouseCursor(m_cursorH);
			break;
		case CursorType::Vertical:
			m_window.setMouseCursor(m_cursorV);
			break;
		case CursorType::DiagonalNWSE:
			m_window.setMouseCursor(m_cursorD1);
			break;
		case CursorType::DiagonalNESW:
			m_window.setMouseCursor(m_cursorD2);
			break;
		}
	}

	[[nodiscard]] const Toolbar& GetToolbar() const { return m_toolbar; }
	const shapes::Picture& m_picture;
	const EditorState& m_state;
	gfx::ICanvas& m_canvas;
	sf::RenderWindow& m_window;
	sf::Font& m_font;
	const Toolbar& m_toolbar;
	sf::Cursor m_cursorArrow{ sf::Cursor::Type::Arrow };
	sf::Cursor m_cursorH{ sf::Cursor::Type::SizeHorizontal };
	sf::Cursor m_cursorV{ sf::Cursor::Type::SizeVertical };
	sf::Cursor m_cursorD1{ sf::Cursor::Type::SizeTopLeftBottomRight };
	sf::Cursor m_cursorD2{ sf::Cursor::Type::SizeBottomLeftTopRight };
};
#endif //L3_EDITORVIEW_H